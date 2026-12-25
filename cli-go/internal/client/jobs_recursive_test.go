package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/piyush-gambhir/jenkins-cli/cli-go/internal/config"
)

const folderClass = "com.cloudbees.hudson.plugins.folder.Folder"

// folderTree serves a nested folder layout: "" is the root, "a" is /job/a,
// "a/b" is /job/a/job/b. Leaves are plain jobs.
func folderTree(t *testing.T, tree map[string][]Job, delay time.Duration, inFlight, maxInFlight *atomic.Int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if inFlight != nil {
			n := inFlight.Add(1)
			defer inFlight.Add(-1)
			for {
				m := maxInFlight.Load()
				if n <= m || maxInFlight.CompareAndSwap(m, n) {
					break
				}
			}
		}
		time.Sleep(delay)
		p := strings.TrimSuffix(r.URL.Path, "/api/json")
		p = strings.TrimPrefix(p, "/job/")
		p = strings.ReplaceAll(p, "/job/", "/")
		jobs, ok := tree[p]
		if !ok {
			http.Error(w, "no such folder "+p, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(JobListResponse{Jobs: jobs})
	}
}

func names(jobs []Job) []string {
	out := make([]string, len(jobs))
	for i, j := range jobs {
		out[i] = j.FullName
	}
	return out
}

func TestListJobsRecursivePreservesDepthFirstOrder(t *testing.T) {
	tree := map[string][]Job{
		"": {
			{Name: "a", Class: folderClass},
			{Name: "top", FullName: "top"},
			{Name: "b", Class: folderClass},
		},
		"a": {
			{Name: "a1", FullName: "a/a1"},
			{Name: "deep", Class: folderClass},
			{Name: "a2", FullName: "a/a2"},
		},
		"a/deep":  {{Name: "d1", FullName: "a/deep/d1"}},
		"b":       {{Name: "b1", FullName: "b/b1"}, {Name: "empty", Class: folderClass}},
		"b/empty": {},
	}
	ts, c := newJobTestServer(folderTree(t, tree, 0, nil, nil))
	defer ts.Close()

	jobs, err := c.ListJobsRecursive("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"a/a1", "a/deep/d1", "a/a2", "top", "b/b1"}
	if got := names(jobs); !reflect.DeepEqual(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestListJobsRecursiveFromSubfolder(t *testing.T) {
	tree := map[string][]Job{
		"team":     {{Name: "svc", Class: folderClass}, {Name: "j", FullName: "team/j"}},
		"team/svc": {{Name: "s1", FullName: "team/svc/s1"}},
	}
	ts, c := newJobTestServer(folderTree(t, tree, 0, nil, nil))
	defer ts.Close()

	jobs, err := c.ListJobsRecursive("team")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := names(jobs), []string{"team/svc/s1", "team/j"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestListJobsRecursiveBoundsConcurrency(t *testing.T) {
	tree := map[string][]Job{"": nil}
	for i := 0; i < 40; i++ {
		name := fmt.Sprintf("f%02d", i)
		tree[""] = append(tree[""], Job{Name: name, Class: folderClass})
		tree[name] = []Job{{Name: "j", FullName: name + "/j"}}
	}
	var inFlight, maxInFlight atomic.Int64
	ts, c := newJobTestServer(folderTree(t, tree, 20*time.Millisecond, &inFlight, &maxInFlight))
	defer ts.Close()

	jobs, err := c.ListJobsRecursive("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 40 {
		t.Fatalf("expected 40 jobs, got %d", len(jobs))
	}
	for i, j := range jobs {
		if want := fmt.Sprintf("f%02d/j", i); j.FullName != want {
			t.Fatalf("jobs[%d] = %q, want %q", i, j.FullName, want)
		}
	}
	if m := maxInFlight.Load(); m > listJobsConcurrency {
		t.Fatalf("max in-flight requests = %d, want <= %d", m, listJobsConcurrency)
	}
	if m := maxInFlight.Load(); m < 2 {
		t.Fatalf("max in-flight requests = %d, expected folders to be fetched concurrently", m)
	}
}

func TestListJobsRecursiveReportsFirstFailure(t *testing.T) {
	tree := map[string][]Job{
		"": {
			{Name: "ok", Class: folderClass},
			{Name: "broken", Class: folderClass},
			{Name: "later", Class: folderClass},
		},
		"ok":    {{Name: "j", FullName: "ok/j"}},
		"later": {{Name: "j", FullName: "later/j"}},
		// "broken" is missing, so the server answers 404.
	}
	ts, c := newJobTestServer(folderTree(t, tree, 0, nil, nil))
	defer ts.Close()

	jobs, err := c.ListJobsRecursive("")
	if err == nil {
		t.Fatalf("expected an error, got jobs %v", names(jobs))
	}
	if errors.Is(err, errWalkAborted) {
		t.Fatalf("expected the real failure, got %v", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("expected a 404 APIError, got %v", err)
	}
	if jobs != nil {
		t.Fatalf("expected no partial result, got %v", names(jobs))
	}
}

// TestNewClientReusesConnections guards the transport policy: sequential
// reads share one TCP connection (no DisableKeepAlives regression), and every
// write gets a connection of its own.
func TestNewClientReusesConnections(t *testing.T) {
	var mu sync.Mutex
	readAddrs := map[string]int{}
	var writeAddrs []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		switch {
		case r.URL.Path == "/crumbIssuer/api/json":
			// No crumb; not counted.
		case r.Method == http.MethodGet:
			readAddrs[r.RemoteAddr]++
		default:
			writeAddrs = append(writeAddrs, r.RemoteAddr)
		}
		mu.Unlock()
		if r.URL.Path == "/crumbIssuer/api/json" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jobs":[]}`))
	}))
	defer ts.Close()

	c := NewClient(config.Profile{URL: ts.URL, Username: "admin", Token: "tok"})
	for i := 0; i < 5; i++ {
		if _, err := c.ListJobs(""); err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
	}
	mu.Lock()
	if len(readAddrs) != 1 {
		mu.Unlock()
		t.Fatalf("5 sequential GETs used %d connections, want 1: %v", len(readAddrs), readAddrs)
	}
	mu.Unlock()

	// Writes must never ride a pooled connection: a stale socket would make
	// a POST fail after its bytes were sent, and net/http cannot retry it.
	for i := 0; i < 3; i++ {
		if _, err := c.Post("/job/x/build", nil); err != nil {
			t.Fatalf("post %d: %v", i, err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	seen := map[string]bool{}
	for _, a := range writeAddrs {
		if seen[a] || readAddrs[a] > 0 {
			t.Fatalf("write reused connection %s (writes %v, reads %v)", a, writeAddrs, readAddrs)
		}
		seen[a] = true
	}
	if len(writeAddrs) != 3 {
		t.Fatalf("server saw %d writes, want 3", len(writeAddrs))
	}
}

// dropOnce fails the first request for a path the way a reset socket does.
type dropOnce struct {
	next    http.RoundTripper
	path    string
	dropped atomic.Bool
}

func (d *dropOnce) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Path == d.path && d.dropped.CompareAndSwap(false, true) {
		return nil, syscall.ECONNRESET
	}
	return d.next.RoundTrip(r)
}

func TestListJobsRecursiveRetriesDroppedConnectionOnce(t *testing.T) {
	tree := map[string][]Job{
		"":  {{Name: "a", Class: folderClass}, {Name: "b", Class: folderClass}},
		"a": {{Name: "j", FullName: "a/j"}},
		"b": {{Name: "j", FullName: "b/j"}},
	}
	ts, c := newJobTestServer(folderTree(t, tree, 0, nil, nil))
	defer ts.Close()
	drop := &dropOnce{next: c.httpClient.Transport, path: "/job/b/api/json"}
	c.httpClient.Transport = drop

	jobs, err := c.ListJobsRecursive("")
	if err != nil {
		t.Fatalf("a single dropped connection failed the listing: %v", err)
	}
	if !drop.dropped.Load() {
		t.Fatal("test did not inject the dropped connection")
	}
	if got, want := names(jobs), []string{"a/j", "b/j"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestListJobsRecursiveDoesNotRetryHTTPErrors(t *testing.T) {
	var hits atomic.Int64
	ts, c := newJobTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/job/bad/api/json" {
			hits.Add(1)
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(JobListResponse{Jobs: []Job{{Name: "bad", Class: folderClass}}})
	})
	defer ts.Close()

	if _, err := c.ListJobsRecursive(""); err == nil {
		t.Fatal("expected the 500 to fail the listing")
	}
	if n := hits.Load(); n != 1 {
		t.Fatalf("HTTP error status was requested %d times, want 1 (no retry)", n)
	}
}
