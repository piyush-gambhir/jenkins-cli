package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	jpath "github.com/piyush-gambhir/jenkins-cli/cli-go/internal/path"
)

type Job struct {
	Name         string         `json:"name"`
	URL          string         `json:"url"`
	Color        string         `json:"color"`
	FullName     string         `json:"fullName"`
	DisplayName  string         `json:"displayName"`
	Description  string         `json:"description"`
	Buildable    bool           `json:"buildable"`
	InQueue      bool           `json:"inQueue"`
	LastBuild    *BuildRef      `json:"lastBuild"`
	Jobs         []Job          `json:"jobs"`
	Class        string         `json:"_class"`
	Actions      []Action       `json:"actions"`
	Property     []Property     `json:"property"`
	HealthReport []HealthReport `json:"healthReport"`
}

type BuildRef struct {
	Number    int    `json:"number"`
	URL       string `json:"url"`
	Result    string `json:"result"`
	Timestamp int64  `json:"timestamp"`
}

type Action struct {
	Class                string            `json:"_class"`
	ParameterDefinitions []ParamDefinition `json:"parameterDefinitions"`
}

type ParamDefinition struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Description  string `json:"description"`
	DefaultValue any    `json:"defaultParameterValue"`
}

type Property struct {
	Class                string            `json:"_class"`
	ParameterDefinitions []ParamDefinition `json:"parameterDefinitions"`
}

type HealthReport struct {
	Description string `json:"description"`
	Score       int    `json:"score"`
}

type JobListResponse struct {
	Jobs []Job `json:"jobs"`
}

func (c *Client) ListJobs(folder string) ([]Job, error) {
	path := ""
	if folder != "" {
		path = jpath.ToJenkinsPath(folder)
	}

	tree := "jobs[name,url,color,fullName,_class,lastBuild[number,result,timestamp]]"
	query := TreeParam(tree)

	data, err := c.Get(path, query)
	if err != nil {
		return nil, fmt.Errorf("listing jobs: %w", err)
	}

	var resp JobListResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing jobs: %w", err)
	}

	return resp.Jobs, nil
}

// listJobsConcurrency bounds in-flight folder requests during a recursive
// listing. Small enough to be a polite burst for a large instance, and equal
// to the transport's per-host idle pool so every worker reuses a connection.
const listJobsConcurrency = 8

func (c *Client) ListJobsRecursive(folder string) ([]Job, error) {
	w := &jobWalker{c: c, sem: make(chan struct{}, listJobsConcurrency)}
	return w.walk(folder)
}

// errWalkAborted marks folders skipped because another folder already failed.
var errWalkAborted = errors.New("recursive job listing aborted")

// retryableDrop reports whether err is a connection-level failure (reset,
// EOF, refused) rather than an HTTP error status, a timeout, or cancellation.
func retryableDrop(err error) bool {
	if err == nil {
		return false
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return false
	}
	var urlErr *url.Error
	return errors.As(err, &urlErr)
}

// jobWalker lists folders concurrently while keeping the output in the same
// depth-first order as a sequential walk. The semaphore is held only around
// each HTTP request, never while waiting for children, so it cannot deadlock.
type jobWalker struct {
	c      *Client
	sem    chan struct{}
	failed atomic.Bool
}

func (w *jobWalker) walk(folder string) ([]Job, error) {
	if w.failed.Load() {
		return nil, errWalkAborted
	}
	w.sem <- struct{}{}
	jobs, err := w.c.ListJobs(folder)
	if retryableDrop(err) && w.c.ctx.Err() == nil {
		// A large listing makes many requests; one reset socket should
		// not fail all of them. The folder GET is idempotent, so retry
		// once on a connection-level failure.
		jobs, err = w.c.ListJobs(folder)
	}
	<-w.sem
	if err != nil {
		w.failed.Store(true)
		return nil, err
	}

	type subtree struct {
		jobs []Job
		err  error
	}
	subs := make([]subtree, len(jobs))
	var wg sync.WaitGroup
	for i, j := range jobs {
		if !isFolder(j) {
			continue
		}
		prefix := j.Name
		if folder != "" {
			prefix = folder + "/" + j.Name
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			subs[i].jobs, subs[i].err = w.walk(prefix)
		}()
	}
	wg.Wait()

	var result []Job
	var firstErr error
	for i, j := range jobs {
		if !isFolder(j) {
			result = append(result, j)
			continue
		}
		if err := subs[i].err; err != nil {
			// Report the first real failure in depth-first order, not a
			// sibling that was merely skipped because of it.
			if firstErr == nil || (errors.Is(firstErr, errWalkAborted) && !errors.Is(err, errWalkAborted)) {
				firstErr = err
			}
			continue
		}
		result = append(result, subs[i].jobs...)
	}
	if firstErr != nil {
		return nil, firstErr
	}
	return result, nil
}

func isFolder(j Job) bool {
	return j.Class == "com.cloudbees.hudson.plugins.folder.Folder" ||
		j.Class == "org.jenkinsci.plugins.workflow.multibranch.WorkflowMultiBranchProject" ||
		j.Class == "jenkins.branch.OrganizationFolder" ||
		len(j.Jobs) > 0
}

func (c *Client) GetJob(jobPath string) (*Job, error) {
	path := jpath.ToJenkinsPath(jobPath)

	data, err := c.Get(path, nil)
	if err != nil {
		return nil, fmt.Errorf("getting job: %w", err)
	}

	var job Job
	if err := json.Unmarshal(data, &job); err != nil {
		return nil, fmt.Errorf("parsing job: %w", err)
	}

	return &job, nil
}

func (c *Client) GetJobConfig(jobPath string) (string, error) {
	path := jpath.ToJenkinsPath(jobPath) + "/config.xml"

	data, err := c.GetRaw(path, nil)
	if err != nil {
		return "", fmt.Errorf("getting job config: %w", err)
	}

	return string(data), nil
}

func (c *Client) CreateJob(folder, name, configXML string) error {
	path := "/createItem"
	if folder != "" {
		path = jpath.ToJenkinsPath(folder) + "/createItem"
	}

	query := url.Values{"name": {name}}

	_, _, err := c.PostXML(path, query, configXML)
	if err != nil {
		return fmt.Errorf("creating job: %w", err)
	}

	return nil
}

func (c *Client) UpdateJobConfig(jobPath, configXML string) error {
	path := jpath.ToJenkinsPath(jobPath) + "/config.xml"

	_, _, err := c.PostXML(path, nil, configXML)
	if err != nil {
		return fmt.Errorf("updating job config: %w", err)
	}

	return nil
}

func (c *Client) CopyJob(srcName, destName, folder string) error {
	path := "/createItem"
	if folder != "" {
		path = jpath.ToJenkinsPath(folder) + "/createItem"
	}

	query := url.Values{
		"name": {destName},
		"mode": {"copy"},
		"from": {srcName},
	}

	_, err := c.Post(path, query)
	if err != nil {
		return fmt.Errorf("copying job: %w", err)
	}

	return nil
}

func (c *Client) RenameJob(jobPath, newName string) error {
	path := jpath.ToJenkinsPath(jobPath) + "/doRename"
	query := url.Values{"newName": {newName}}

	_, err := c.Post(path, query)
	if err != nil {
		return fmt.Errorf("renaming job: %w", err)
	}

	return nil
}

func (c *Client) DeleteJob(jobPath string) error {
	path := jpath.ToJenkinsPath(jobPath) + "/doDelete"

	_, err := c.Post(path, nil)
	if err != nil {
		return fmt.Errorf("deleting job: %w", err)
	}

	return nil
}

func (c *Client) EnableJob(jobPath string) error {
	path := jpath.ToJenkinsPath(jobPath) + "/enable"

	_, err := c.Post(path, nil)
	if err != nil {
		return fmt.Errorf("enabling job: %w", err)
	}

	return nil
}

func (c *Client) DisableJob(jobPath string) error {
	path := jpath.ToJenkinsPath(jobPath) + "/disable"

	_, err := c.Post(path, nil)
	if err != nil {
		return fmt.Errorf("disabling job: %w", err)
	}

	return nil
}

func (c *Client) WipeWorkspace(jobPath string) error {
	path := jpath.ToJenkinsPath(jobPath) + "/doWipeOutWorkspace"

	_, err := c.Post(path, nil)
	if err != nil {
		return fmt.Errorf("wiping workspace: %w", err)
	}

	return nil
}

type QueueLocation struct {
	QueueURL string
	QueueID  int
}

func (c *Client) TriggerBuild(jobPath string, params map[string]string) (*QueueLocation, error) {
	jp := jpath.ToJenkinsPath(jobPath)

	opts := requestOptions{method: "POST", path: jp + "/build", stopAt303: true}
	if len(params) > 0 {
		form := url.Values{}
		for k, v := range params {
			form.Set(k, v)
		}
		opts.path = jp + "/buildWithParameters"
		opts.body = strings.NewReader(form.Encode())
		opts.contentType = "application/x-www-form-urlencoded"
	}

	resp, err := c.doRequest(opts)
	if err != nil {
		return nil, fmt.Errorf("triggering build: %w", err)
	}
	defer resp.Body.Close()
	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("triggering build: %w", err)
	}

	loc := resp.Header.Get("Location")
	if loc == "" {
		return &QueueLocation{}, nil
	}

	return &QueueLocation{QueueURL: loc}, nil
}

func (c *Client) TriggerBuildAndWait(jobPath string, params map[string]string, timeout time.Duration) (*Build, error) {
	ql, err := c.TriggerBuild(jobPath, params)
	if err != nil {
		return nil, err
	}

	if ql.QueueURL == "" {
		return nil, fmt.Errorf("no queue location returned")
	}

	build, err := c.WaitForQueuedBuild(ql.QueueURL, timeout)
	if err != nil {
		return nil, err
	}

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		b, err := c.GetBuild(jobPath, build.Number)
		if err != nil {
			return nil, err
		}
		if !b.Building {
			return b, nil
		}
		if err := c.sleep(c.getPollInterval()); err != nil {
			return nil, err
		}
	}

	return nil, fmt.Errorf("build timed out after %s", timeout)
}

func (c *Client) WaitForQueuedBuild(queueURL string, timeout time.Duration) (*BuildRef, error) {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		data, err := c.GetRaw(c.queueItemPath(queueURL)+"/api/json", nil)
		if err != nil {
			return nil, fmt.Errorf("checking queue: %w", err)
		}

		var item QueueItem
		if err := json.Unmarshal(data, &item); err != nil {
			return nil, fmt.Errorf("parsing queue item: %w", err)
		}

		if item.Executable.Number > 0 {
			return &BuildRef{
				Number: item.Executable.Number,
				URL:    item.Executable.URL,
			}, nil
		}

		if item.Cancelled {
			return nil, fmt.Errorf("build was cancelled in queue")
		}

		if err := c.sleep(c.getPollInterval()); err != nil {
			return nil, err
		}
	}

	return nil, fmt.Errorf("timed out waiting for build to start")
}

func (c *Client) queueItemPath(queueURL string) string {
	p := queueURL
	if u, err := url.Parse(queueURL); err == nil {
		p = u.Path
	}
	if base, err := url.Parse(c.baseURL); err == nil && base.Path != "" && strings.HasPrefix(p, base.Path+"/") {
		p = strings.TrimPrefix(p, base.Path)
	}
	return strings.TrimRight(p, "/")
}
