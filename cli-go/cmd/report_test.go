package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/piyush-gambhir/jenkins-cli/cli-go/internal/report"
)

var (
	reportBinOnce sync.Once
	reportBinDir  string
	reportBin     string
	reportBinErr  error
)

func TestMain(m *testing.M) {
	code := m.Run()
	if reportBinDir != "" {
		_ = os.RemoveAll(reportBinDir)
	}
	os.Exit(code)
}

// testBinary builds the jenkins binary once, so these tests go through Execute
// (which records failures) exactly like a user would.
func testBinary(t *testing.T) string {
	t.Helper()
	reportBinOnce.Do(func() {
		reportBinDir, reportBinErr = os.MkdirTemp("", "jenkins-report-test-")
		if reportBinErr != nil {
			return
		}
		reportBin = filepath.Join(reportBinDir, "jenkins")
		if runtime.GOOS == "windows" {
			reportBin += ".exe"
		}
		out, err := exec.Command("go", "build", "-o", reportBin, "..").CombinedOutput()
		if err != nil {
			reportBinErr = err
			reportBin = string(out)
		}
	})
	if reportBinErr != nil {
		t.Fatalf("building jenkins: %v\n%s", reportBinErr, reportBin)
	}
	return reportBin
}

// fakeGH installs a gh stub that logs each call and answers `issue list` with
// listJSON; it returns the log path.
func fakeGH(t *testing.T, listJSON string) (binDir, logPath string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell stub")
	}
	binDir = t.TempDir()
	logPath = filepath.Join(binDir, "calls.log")
	script := `#!/bin/sh
echo "ARGS: $*" >> "` + logPath + `"
case "$1 $2" in
  "issue list") printf '%s' '` + listJSON + `' ;;
  "issue create") cat >> "` + logPath + `"; echo "https://github.com/piyush-gambhir/jenkins-cli/issues/42" ;;
  "issue comment") cat >> "` + logPath + `" ;;
esac
`
	if err := os.WriteFile(filepath.Join(binDir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return binDir, logPath
}

// mockJenkins answers every request with a 404 that echoes private-looking data.
func mockJenkins(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`job acme-payments/deploy-prod not found for bob@acme.com on ci.acme-corp.internal`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func runReport(t *testing.T, binDir, cfgHome string, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.Command(testBinary(t), args...)
	cmd.Env = append(os.Environ(), "PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"XDG_CONFIG_HOME="+cfgHome, "JENKINS_NO_UPDATE_NOTIFIER=1", "JENKINS_URL="+mockJenkins(t),
		"JENKINS_USER=bob@acme.com", "JENKINS_TOKEN=jenkins_secret_token_123")
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

func TestReportBugFilesScrubbedIssueWithLastFailure(t *testing.T) {
	bin, log := fakeGH(t, `[]`)
	cfg := t.TempDir()
	// a failing command with private values
	if _, _, err := runReport(t, bin, cfg, "job", "get", "acme-payments/deploy-prod", "-s", mockJenkins(t)); err == nil {
		t.Fatal("expected job get to fail against the 404 mock")
	}
	out, stderr, err := runReport(t, bin, cfg, "report-bug", "--title", "job get fails for bob@acme.com", "-d", "while checking https://ci.acme-corp.internal/job/deploy-prod", "-o", "json")
	if err != nil {
		t.Fatalf("%v %s", err, stderr)
	}
	var res struct{ Action, URL string }
	if jerr := json.Unmarshal([]byte(out), &res); jerr != nil || res.Action != "created" || !strings.HasSuffix(res.URL, "/issues/42") {
		t.Fatalf("result = %q (%v)", out, jerr)
	}
	calls, _ := os.ReadFile(log)
	c := string(calls)
	for _, want := range []string{"issue create -R piyush-gambhir/jenkins-cli --title [jenkins] job get fails for <email>",
		"--label agent-report", "jenkins job get <value> -s <value>", "### Error", "auth: api_token"} {
		if !strings.Contains(c, want) {
			t.Errorf("gh calls lack %q:\n%s", want, c)
		}
	}
	for _, leak := range []string{"acme", "bob@", "jenkins_secret_token_123", "deploy-prod", "127.0.0.1"} {
		if strings.Contains(c, leak) {
			t.Errorf("report leaked %q:\n%s", leak, c)
		}
	}
}

func TestReportBugCommentsOnDuplicateAndDryRunFilesNothing(t *testing.T) {
	bin, log := fakeGH(t, `[{"number":7,"title":"[jenkins] crash on list","url":"https://github.com/piyush-gambhir/jenkins-cli/issues/7"}]`)
	cfg := t.TempDir()
	if out, stderr, err := runReport(t, bin, cfg, "--read-only", "report-bug", "--title", "crash on list", "--dry-run"); err != nil || !strings.Contains(out, "Title: [jenkins] crash on list") {
		t.Fatalf("dry run: %v %q %q", err, out, stderr)
	}
	if calls, _ := os.ReadFile(log); len(calls) != 0 {
		t.Fatalf("dry run called gh: %s", calls)
	}
	out, stderr, err := runReport(t, bin, cfg, "report-bug", "--title", "crash on list", "-o", "json")
	if err != nil || !strings.Contains(out, `"commented"`) || !strings.Contains(out, "/issues/7") {
		t.Fatalf("duplicate: %v %q %q", err, out, stderr)
	}
	if calls, _ := os.ReadFile(log); !strings.Contains(string(calls), "ARGS: issue comment 7") || strings.Contains(string(calls), "issue create") {
		t.Fatalf("expected a comment on #7, got:\n%s", calls)
	}
}

func TestReportBugWithoutGHPrintsLink(t *testing.T) {
	cfg := t.TempDir()
	empty := t.TempDir() // no gh on PATH
	cmd := exec.Command(testBinary(t), "report-bug", "--title", "something broke")
	cmd.Env = append(os.Environ(), "PATH="+empty, "XDG_CONFIG_HOME="+cfg, "JENKINS_NO_UPDATE_NOTIFIER=1")
	out, err := cmd.Output()
	if err != nil || !strings.HasPrefix(string(out), "https://github.com/piyush-gambhir/jenkins-cli/issues/new?") {
		t.Fatalf("%v %q", err, out)
	}
}

func TestReportBugRejectsTokenShorthandAsTitle(t *testing.T) {
	cfg := t.TempDir()
	cmd := exec.Command(testBinary(t), "report-bug", "-t", "something broke", "--dry-run")
	cmd.Env = append(os.Environ(), "PATH="+t.TempDir(), "XDG_CONFIG_HOME="+cfg, "JENKINS_NO_UPDATE_NOTIFIER=1")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "--title") {
		t.Fatalf("want an error pointing at --title, got %v %q", err, out)
	}
}

func TestFailureValuesRemovedFromEchoedError(t *testing.T) {
	args := []string{"job", "get", "acme-payments/deploy-prod", "--server=https://ci.acme.internal", "-o", "json"}
	masked, values := maskedCommandLine(args)
	if masked != "jenkins job get <value> --server=<value> -o <value>" {
		t.Errorf("masked = %q", masked)
	}
	msg := `getting job: job acme-payments/deploy-prod not found (folder acme-payments, job deploy-prod)`
	got := report.ScrubValues(msg, values)
	for _, leak := range []string{"acme-payments", "deploy-prod"} {
		if strings.Contains(got, leak) {
			t.Errorf("typed value %q survived: %s", leak, got)
		}
	}
	if !strings.Contains(got, "getting job: job <value> not found") {
		t.Errorf("message mangled: %s", got)
	}
	// a typed value that matches the placeholder word must still be removed
	// (report.ScrubValues may nest it as <<value>>; only a leak matters here)
	_, values = maskedCommandLine([]string{"job", "get", "value"})
	if got := report.ScrubValues("job value not found", values); strings.Contains(strings.ReplaceAll(got, "<value>", ""), "value") || !strings.HasPrefix(got, "job <") {
		t.Errorf("value arg: %q", got)
	}
}

func TestReportBugOffSwitch(t *testing.T) {
	bin, log := fakeGH(t, `[]`)
	cfg := t.TempDir()
	t.Setenv("JENKINS_NO_BUG_REPORTS", "1") // inherited by the binary through os.Environ
	_, _, _ = runReport(t, bin, cfg, "job", "get", "acme-payments/deploy-prod")
	if _, err := os.Stat(filepath.Join(cfg, "jenkins-cli", "last-failure.json")); err == nil {
		t.Fatal("a failure was recorded with JENKINS_NO_BUG_REPORTS=1")
	}
	_, stderr, err := runReport(t, bin, cfg, "report-bug", "--title", "something broke")
	if err == nil || !strings.Contains(stderr, "JENKINS_NO_BUG_REPORTS") {
		t.Fatalf("report-bug while off: %v %q", err, stderr)
	}
	if calls, _ := os.ReadFile(log); len(calls) != 0 {
		t.Fatalf("gh was called while reporting is off: %s", calls)
	}
}
