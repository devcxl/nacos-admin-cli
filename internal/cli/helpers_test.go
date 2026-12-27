package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type recordedRequest struct {
	Method string
	Path   string
	Query  string
	Header http.Header
	Body   string
}

type fakeNacos struct {
	mu       sync.Mutex
	server   *httptest.Server
	requests []recordedRequest
	handler  func(w http.ResponseWriter, r *http.Request, body []byte)
}

func newFakeNacos(t *testing.T, handler func(w http.ResponseWriter, r *http.Request, body []byte)) *fakeNacos {
	t.Helper()
	f := &fakeNacos{handler: handler}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		f.mu.Lock()
		f.requests = append(f.requests, recordedRequest{
			Method: r.Method,
			Path:   r.URL.Path,
			Query:  r.URL.RawQuery,
			Header: r.Header.Clone(),
			Body:   string(body),
		})
		f.mu.Unlock()
		f.handler(w, r, body)
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeNacos) url() string { return f.server.URL }

func (f *fakeNacos) reqs() []recordedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]recordedRequest(nil), f.requests...)
}

func (f *fakeNacos) last() recordedRequest {
	r := f.reqs()
	if len(r) == 0 {
		return recordedRequest{}
	}
	return r[len(r)-1]
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func okData(w http.ResponseWriter, dataJSON string) {
	writeJSON(w, http.StatusOK, `{"code":0,"message":"success","data":`+dataJSON+`}`)
}

type runOpts struct {
	env   map[string]string
	stdin string
	home  string
	dir   string
	app   func(*App)
}

type runResult struct {
	stdout string
	stderr string
	code   int
}

func runCLI(t *testing.T, args []string, opts ...runOpts) runResult {
	t.Helper()
	var o runOpts
	if len(opts) > 0 {
		o = opts[0]
	}
	home := o.home
	if home == "" {
		home = t.TempDir()
	}
	dir := o.dir
	if dir == "" {
		dir = t.TempDir()
	}
	var out, errBuf bytes.Buffer
	app := &App{
		Version: "test",
		Stdin:   strings.NewReader(o.stdin),
		Stdout:  &out,
		Stderr:  &errBuf,
		Getenv: func(k string) string {
			if o.env != nil {
				if v, ok := o.env[k]; ok {
					return v
				}
			}
			return ""
		},
		Dir:  dir,
		Home: home,
	}
	if o.app != nil {
		o.app(app)
	}
	code := app.Run(args)
	return runResult{stdout: out.String(), stderr: errBuf.String(), code: code}
}

func writeFile(t *testing.T, dir, name, content string, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	return p
}

func mustJSON(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("invalid JSON %q: %v", s, err)
	}
	return m
}

func serverURL(f *fakeNacos) string { return f.server.URL + "/nacos" }

type reqCase struct {
	name         string
	args         []string
	method       string
	path         string
	query        map[string]string
	form         map[string]string
	jsonBody     string
	bodyContains string
	multipart    bool
	noBody       bool
}

func assertReqCases(t *testing.T, fake *fakeNacos, cases []reqCase, opts ...runOpts) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := len(fake.reqs())
			args := append([]string{"--server", serverURL(fake)}, tc.args...)
			res := runCLI(t, args, opts...)
			if res.code != 0 {
				t.Fatalf("exit=%d stderr=%q", res.code, res.stderr)
			}
			reqs := fake.reqs()[before:]
			if len(reqs) != 1 {
				t.Fatalf("expected 1 request, got %d: %+v", len(reqs), reqs)
			}
			r := reqs[0]
			if r.Method != tc.method {
				t.Errorf("method = %s, want %s", r.Method, tc.method)
			}
			if r.Path != tc.path {
				t.Errorf("path = %s, want %s", r.Path, tc.path)
			}
			q, err := url.ParseQuery(r.Query)
			if err != nil {
				t.Fatalf("parse query %q: %v", r.Query, err)
			}
			for k, v := range tc.query {
				if got := q.Get(k); got != v {
					t.Errorf("query %s = %q, want %q (all: %s)", k, got, v, r.Query)
				}
			}
			ct := r.Header.Get("Content-Type")
			if tc.jsonBody != "" {
				if r.Body != tc.jsonBody {
					t.Errorf("json body = %q, want %q", r.Body, tc.jsonBody)
				}
				if !strings.Contains(ct, "application/json") {
					t.Errorf("content-type = %q, want application/json", ct)
				}
			}
			if tc.multipart {
				if !strings.Contains(ct, "multipart/form-data") {
					t.Errorf("content-type = %q, want multipart/form-data", ct)
				}
				if tc.bodyContains != "" && !strings.Contains(r.Body, tc.bodyContains) {
					t.Errorf("multipart body missing %q", tc.bodyContains)
				}
			}
			if tc.form != nil {
				f, err := url.ParseQuery(r.Body)
				if err != nil {
					t.Fatalf("parse form %q: %v", r.Body, err)
				}
				for k, v := range tc.form {
					if got := f.Get(k); got != v {
						t.Errorf("form %s = %q, want %q (body: %s)", k, got, v, r.Body)
					}
				}
				if !strings.Contains(ct, "application/x-www-form-urlencoded") {
					t.Errorf("content-type = %q, want form-urlencoded", ct)
				}
			}
			if tc.noBody && r.Body != "" {
				t.Errorf("expected empty body, got %q", r.Body)
			}
		})
	}
}
