package cmd

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/piyush-gambhir/jenkins-cli/cli-go/internal/config"
	"github.com/piyush-gambhir/jenkins-cli/cli-go/internal/output"
	"github.com/piyush-gambhir/jenkins-cli/cli-go/internal/report"
	"github.com/piyush-gambhir/jenkins-cli/cli-go/internal/version"
)

// reportRepo receives bug reports.
const reportRepo = "piyush-gambhir/jenkins-cli"

// recentFailure is how old the last failure may be and still be attached by default.
const recentFailure = 15 * time.Minute

// reportAllowedHosts are public hosts that are the same for every user, so
// they can stay in reports. Jenkins is self-hosted: every server host is
// private, and subdomains of an allowed host are kept too.
var reportAllowedHosts = []string{"github.com"}

func reportConfig() report.Config {
	return report.Config{
		App:          "jenkins",
		Repo:         reportRepo,
		Dir:          config.ConfigDir(),
		Version:      version.Version,
		Commit:       version.Commit,
		Auth:         reportAuthType(),
		AllowedHosts: reportAllowedHosts,
	}
}

// reportAuthType names the auth method in use (never a credential). Jenkins
// always uses HTTP basic auth with a username and API token.
func reportAuthType() string {
	if os.Getenv("JENKINS_TOKEN") != "" {
		return "api_token"
	}
	if cfg != nil {
		name := profileFlag
		if name == "" {
			name = cfg.CurrentProfile
		}
		if p, ok := cfg.Profiles[name]; ok && p.Token != "" {
			return "api_token"
		}
	}
	return ""
}

func newReportBugCmd() *cobra.Command {
	var title, desc string
	var noLast, last, dryRun bool
	c := &cobra.Command{
		Use:     "report-bug",
		Aliases: []string{"bug", "report"},
		Short:   "Report a bug in this CLI to its maintainers (scrubbed GitHub issue)",
		Long: `Report a bug in this CLI as a GitHub issue on ` + reportRepo + `.

Use it when the CLI itself misbehaves: a crash, wrong or missing output, a
confusing error, a flag that does not work, or a missing feature you needed.
Not for login problems, typos, permission errors or Jenkins outages.

The last failed jenkins command (if it failed in the last 15 minutes) is
attached automatically. Everything is scrubbed before it leaves your machine:
the command keeps only its words and flag names, and tokens, emails, URLs,
hosts, IPs, ids, issue keys and quoted text are removed from the error and from
your title and description. The report includes the CLI version, OS and auth
method, never your server, jobs or account.

Filed with the GitHub CLI (gh) when it is installed and signed in; an open
report with the same title gets a comment instead of a duplicate. Without gh,
a prefilled link to open the issue is printed. At most 5 reports a day.

The title flag is --title (-t is the global --token flag in jenkins).`,
		Example: `  jenkins report-bug --title "build log --follow stops early" -d "Ran build log <job> --follow; it exited before the build finished"
  jenkins report-bug --title "crash on job list --recursive" --dry-run`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("token") {
				return errors.New("-t is the global --token flag in jenkins; pass the report title with --title")
			}
			if strings.TrimSpace(title) == "" {
				return errors.New("a title is required (--title): one line saying what broke")
			}
			rc := reportConfig()
			r := report.Report{Title: title, Description: desc}
			if !noLast {
				f, err := report.LastFailure(rc)
				switch {
				case err == nil && (last || failedRecently(f.At)):
					r.Failure = f
				case last:
					return err
				}
			}
			machine := outFormat != output.FormatTable
			if dryRun {
				t, body := report.Preview(rc, r)
				if machine {
					return output.Print(os.Stdout, outFormat, map[string]any{"title": t, "body": body, "repo": rc.Repo}, nil)
				}
				fmt.Printf("Title: %s\n\n%s", t, body)
				return nil
			}
			res, err := report.Submit(rc, r)
			if err != nil {
				return err
			}
			if !quietFlag {
				switch res.Action {
				case "created":
					fmt.Fprintf(os.Stderr, "Filed %s\n", res.URL)
				case "commented":
					fmt.Fprintf(os.Stderr, "An open report has the same title; added this occurrence to %s\n", res.URL)
				default:
					fmt.Fprintln(os.Stderr, "GitHub CLI (gh) is not available or not signed in. Open this link to file the report:")
				}
			}
			if machine {
				return output.Print(os.Stdout, outFormat, res, nil)
			}
			fmt.Println(res.URL)
			return nil
		},
	}
	c.Flags().StringVar(&title, "title", "", "One line: what broke (required)")
	c.Flags().StringVarP(&desc, "description", "d", "", "What you ran, what you expected, what happened instead")
	c.Flags().BoolVar(&last, "last", false, "Attach the last failed command even if it is older than 15 minutes")
	c.Flags().BoolVar(&noLast, "no-last", false, "Do not attach the last failed command")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "Show the report without filing it")
	c.MarkFlagsMutuallyExclusive("last", "no-last")
	return noClient(c)
}

// noClient marks a command that needs no Jenkins login or API client.
func noClient(c *cobra.Command) *cobra.Command {
	if c.Annotations == nil {
		c.Annotations = map[string]string{}
	}
	c.Annotations["no-client"] = "true"
	return c
}

func failedRecently(at string) bool {
	t, err := time.Parse(time.RFC3339, at)
	return err == nil && time.Since(t) < recentFailure
}

// maskedCommandLine renders args with every value replaced, for bug reports.
func maskedCommandLine(args []string) string {
	cur := rootCmd
	isCommand := func(word string, _ int) bool {
		if sub := subcommand(cur, word); sub != nil {
			cur = sub
			return true
		}
		return false
	}
	takesValue := func(name string) bool {
		for c := cur; c != nil; c = c.Parent() {
			for _, fs := range []*pflag.FlagSet{c.Flags(), c.PersistentFlags()} {
				var f *pflag.Flag
				if len(name) == 1 {
					f = fs.ShorthandLookup(name)
				} else {
					f = fs.Lookup(name)
				}
				if f != nil {
					return f.NoOptDefVal == ""
				}
			}
		}
		return false
	}
	return report.MaskArgs("jenkins", args, isCommand, takesValue)
}

// recordFailure keeps a scrubbed copy of a failed command for report-bug.
func recordFailure(args []string, err error) {
	if len(args) > 0 && (args[0] == "report-bug" || args[0] == "bug" || args[0] == "report") {
		return
	}
	if err == nil {
		return
	}
	report.RecordFailure(reportConfig(), maskedCommandLine(args), errors.New(scrubArgValues(args, err.Error())))
}

// scrubArgValues removes the values the user passed (job names, paths, URLs,
// ...) from an error message: the API echoes them back, and names of private
// resources would otherwise survive report.Scrub.
func scrubArgValues(args []string, msg string) string {
	cur := rootCmd
	var vals []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			if _, v, ok := strings.Cut(a, "="); ok {
				vals = append(vals, v)
			}
			continue
		}
		if sub := subcommand(cur, a); sub != nil {
			cur = sub
			continue
		}
		vals = append(vals, a)
	}
	var cands []string
	for _, v := range vals {
		cands = append(cands, v)
		cands = append(cands, strings.FieldsFunc(v, func(r rune) bool { return r == '/' || r == ':' || r == ',' })...)
	}
	sort.Slice(cands, func(i, j int) bool { return len(cands[i]) > len(cands[j]) })
	for _, v := range cands {
		if len(v) < 3 || strings.Trim(v, "0123456789") == "" || slices.Contains([]string{"json", "yaml", "table", "true", "false"}, strings.ToLower(v)) {
			continue
		}
		re := regexp.MustCompile(`(^|[^\w.-])` + regexp.QuoteMeta(v) + `($|[^\w.-])`)
		// twice: adjacent matches share a separator. \x00 cannot match a later value.
		msg = re.ReplaceAllString(re.ReplaceAllString(msg, "${1}\x00${2}"), "${1}\x00${2}")
	}
	return strings.ReplaceAll(msg, "\x00", "<value>")
}

func subcommand(c *cobra.Command, word string) *cobra.Command {
	for _, sub := range c.Commands() {
		if sub.Name() == word || slices.Contains(sub.Aliases, word) {
			return sub
		}
	}
	return nil
}
