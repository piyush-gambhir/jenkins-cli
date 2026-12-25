package client

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestRestart_TreatsRedirectToRestartingPageAsSuccess(t *testing.T) {
	for _, tc := range []struct {
		path    string
		restart func(*Client) error
	}{
		{path: "/restart", restart: (*Client).Restart},
		{path: "/safeRestart", restart: (*Client).SafeRestart},
	} {
		ts, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" && r.URL.Path == tc.path {
				http.Redirect(w, r, "/", http.StatusFound)
				return
			}
			w.WriteHeader(http.StatusServiceUnavailable)
		})

		if err := tc.restart(c); err != nil {
			t.Errorf("%s: expected success, got %v", tc.path, err)
		}
		ts.Close()
	}
}

func TestGetServerInfo_CapturesVersionHeaderInSingleRequest(t *testing.T) {
	cases := []struct {
		name        string
		headerValue string
		wantVersion string
	}{
		{name: "with X-Jenkins header", headerValue: "2.492.1", wantVersion: "2.492.1"},
		{name: "missing X-Jenkins header", headerValue: "", wantVersion: "unknown"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var hits int
			ts, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" && r.URL.Path == "/api/json" {
					hits++
					if tc.headerValue != "" {
						w.Header().Set("X-Jenkins", tc.headerValue)
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"mode":"NORMAL","numExecutors":2,"useSecurity":true}`))
					return
				}
				w.WriteHeader(http.StatusNotFound)
			})
			defer ts.Close()

			info, err := c.GetServerInfo()
			if err != nil {
				t.Fatalf("GetServerInfo failed: %v", err)
			}
			if hits != 1 {
				t.Fatalf("expected 1 GET /api/json request, got %d", hits)
			}
			if info.Version != tc.wantVersion {
				t.Fatalf("expected Version %q, got %q", tc.wantVersion, info.Version)
			}
			raw, err := json.Marshal(info)
			if err != nil {
				t.Fatalf("json.Marshal failed: %v", err)
			}
			var decoded map[string]any
			if err := json.Unmarshal(raw, &decoded); err != nil {
				t.Fatalf("json.Unmarshal failed: %v", err)
			}
			if _, exists := decoded["Version"]; exists {
				t.Fatalf("Version should be omitted from JSON, got %s", raw)
			}
			if _, exists := decoded["version"]; exists {
				t.Fatalf("version should be omitted from JSON, got %s", raw)
			}
		})
	}
}
