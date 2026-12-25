package cmd

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/spf13/cobra"

	"github.com/piyush-gambhir/jenkins-cli/cli-go/internal/output"
)

func TestStatusAndSystemInfo_SingleAPIJSONRequest(t *testing.T) {
	commands := []struct {
		name string
		new  func() *cobra.Command
	}{
		{name: "status", new: newStatusCmd},
		{name: "system info", new: newSystemInfoCmd},
	}

	versions := []struct {
		name   string
		header string
		want   string
	}{
		{name: "with X-Jenkins", header: "2.492.1", want: "2.492.1"},
		{name: "missing X-Jenkins", header: "", want: "unknown"},
	}

	for _, cmdCase := range commands {
		for _, verCase := range versions {
			t.Run(cmdCase.name+"/"+verCase.name, func(t *testing.T) {
				var hits atomic.Int64
				useTestJenkins(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodGet && r.URL.Path == "/api/json" {
						hits.Add(1)
						if verCase.header != "" {
							w.Header().Set("X-Jenkins", verCase.header)
						}
						w.Header().Set("Content-Type", "application/json")
						_, _ = w.Write([]byte(`{"mode":"NORMAL","nodeDescription":"built-in","numExecutors":2,"useSecurity":true,"useCrumbs":true,"quietingDown":false,"description":"main","views":[{"name":"all"}],"primaryView":{"name":"all"}}`))
						return
					}
					w.WriteHeader(http.StatusNotFound)
				}, output.FormatJSON)

				c := cmdCase.new()
				out, err := captureStdout(t, func() error { return c.RunE(c, nil) })
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got := hits.Load(); got != 1 {
					t.Fatalf("expected 1 GET /api/json request, got %d", got)
				}
				var decoded map[string]any
				if err := json.Unmarshal([]byte(out), &decoded); err != nil {
					t.Fatalf("invalid JSON output: %v\nraw: %s", err, out)
				}
				if got := decoded["version"]; got != verCase.want {
					t.Fatalf("expected version %q, got %#v", verCase.want, got)
				}
			})
		}
	}
}
