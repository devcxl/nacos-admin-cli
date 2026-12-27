package cli

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAPIRequests(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.URL.Path == "/nacos/v3/admin/cs/config/export" && r.Header.Get("Accept") == "" {
			// still JSON unless -o path handled separately
		}
		okData(w, `{"ok":true}`)
	})
	zip := writeFile(t, t.TempDir(), "skill.zip", "ZIPDATA", 0o644)
	jsonFile := writeFile(t, t.TempDir(), "body.json", `{"b": 2, "a": 1}`, 0o644)
	cases := []reqCase{
		{"default GET", []string{"api", "/v3/admin/core/namespace/list"}, "GET", "/nacos/v3/admin/core/namespace/list", nil, nil, "", "", false, true},
		{"explicit method lowercase", []string{"api", "get", "/v3/admin/core/state"}, "GET", "/nacos/v3/admin/core/state", nil, nil, "", "", false, true},
		{"nacos prefix tolerated", []string{"api", "GET", "/nacos/v3/admin/core/state"}, "GET", "/nacos/v3/admin/core/state", nil, nil, "", "", false, true},
		{"path with query", []string{"api", "GET", "/v3/admin/core/namespace?namespaceId=dev"}, "GET", "/nacos/v3/admin/core/namespace", map[string]string{"namespaceId": "dev"}, nil, "", "", false, true},
		{"GET -p routes to query", []string{"api", "GET", "/v3/admin/core/namespace", "-p", "namespaceId=dev", "-p", "x=a=b"}, "GET", "/nacos/v3/admin/core/namespace", map[string]string{"namespaceId": "dev", "x": "a=b"}, nil, "", "", false, true},
		{"POST -p routes to form", []string{"api", "POST", "/v3/admin/ns/ops/switches", "-p", "entry=pushEnabled", "-p", "value=true"}, "POST", "/nacos/v3/admin/ns/ops/switches", nil, map[string]string{"entry": "pushEnabled", "value": "true"}, "", "", false, false},
		{"POST -q forces query", []string{"api", "POST", "/v3/admin/ns/ops/switches", "-q", "entry=pushEnabled", "-p", "value=true"}, "POST", "/nacos/v3/admin/ns/ops/switches", map[string]string{"entry": "pushEnabled"}, map[string]string{"value": "true"}, "", "", false, false},
		{"POST --json routes -p to query", []string{"api", "POST", "/v3/admin/cs/config/clone", "-p", "namespaceId=public", "-q", "policy=ABORT", "--json", `{"a":1}`}, "POST", "/nacos/v3/admin/cs/config/clone", map[string]string{"namespaceId": "public", "policy": "ABORT"}, nil, `{"a":1}`, "", false, false},
		{"--json @file", []string{"api", "PUT", "/v3/admin/core/ops/raft", "-q", "command=doSnapshot", "-q", "value=127.0.0.1:7848", "--json", "@" + jsonFile}, "PUT", "/nacos/v3/admin/core/ops/raft", map[string]string{"command": "doSnapshot", "value": "127.0.0.1:7848"}, nil, `{"b":2,"a":1}`, "", false, false},
		{"-F multipart", []string{"api", "POST", "/v3/admin/ai/skills/upload", "-F", "file=@" + zip, "-F", "plain=value", "-p", "overwrite=true"}, "POST", "/nacos/v3/admin/ai/skills/upload", map[string]string{"overwrite": "true"}, nil, "", "skill.zip", true, false},
		{"-F plain only is multipart", []string{"api", "POST", "/v3/admin/ai/skills/upload", "-F", "plain=value"}, "POST", "/nacos/v3/admin/ai/skills/upload", nil, nil, "", `name="plain"`, true, false},
	}
	assertReqCases(t, fake, cases)

	// --json - reads stdin
	res := runCLI(t, []string{"--server", serverURL(fake), "api", "PUT", "/v3/admin/core/ops/raft", "-q", "command=doSnapshot", "-q", "value=x", "--json", "-"}, runOpts{stdin: `{"command":"doSnapshot"}`})
	if res.code != 0 || fake.last().Body != `{"command":"doSnapshot"}` {
		t.Errorf("--json -: code=%d body=%q stderr=%s", res.code, fake.last().Body, res.stderr)
	}
	// repeated keys keep order
	res = runCLI(t, []string{"--server", serverURL(fake), "api", "GET", "/v3/admin/core/state", "-q", "a=1", "-q", "a=2"})
	if res.code != 0 {
		t.Fatalf("repeat query exit=%d stderr=%s", res.code, res.stderr)
	}
	if !strings.Contains(fake.last().Query, "a=1&a=2") {
		t.Errorf("repeated query = %q", fake.last().Query)
	}
	// raw values are passed through without JSON parsing
	res = runCLI(t, []string{"--server", serverURL(fake), "api", "GET", "/v3/admin/core/state", "-q", `raw={"x":1}`})
	if res.code != 0 || !strings.Contains(fake.last().Query, "raw=%7B%22x%22%3A1%7D") {
		t.Errorf("raw query = %q", fake.last().Query)
	}
}

func TestAPIValidation(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) { okData(w, `{}`) })
	before := len(fake.reqs())
	tests := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"out of scope", []string{"api", "GET", "/v3/auth/user/login"}, 2, "outside the allowed /v3/admin/* scope"},
		{"v2 scope", []string{"api", "GET", "/nacos/v1/auth/users"}, 2, "outside the allowed /v3/admin/* scope"},
		{"missing path", []string{"api"}, 2, "api expects [METHOD] <path>"},
		{"too many args", []string{"api", "GET", "/v3/admin/core/state", "extra"}, 2, "api expects [METHOD] <path>"},
		{"bad method", []string{"api", "TRACE", "/v3/admin/core/state"}, 2, "unsupported HTTP method"},
		{"bad param", []string{"api", "GET", "/v3/admin/core/state", "-p", "novalue"}, 2, "expected k=v"},
		{"json and file conflict", []string{"api", "POST", "/v3/admin/core/state", "--json", "{}", "-F", "a=b"}, 2, "cannot be combined"},
		{"table rejected", []string{"api", "GET", "/v3/admin/core/state", "--format", "table"}, 2, "table is not supported"},
		{"invalid json", []string{"api", "POST", "/v3/admin/core/state", "--json", "{bad"}, 2, "invalid JSON for --json"},
		{"missing file", []string{"api", "POST", "/v3/admin/ai/skills/upload", "-F", "file=@/no/such/file"}, 2, "file not found"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := runCLI(t, append([]string{"--server", serverURL(fake)}, tc.args...))
			if res.code != tc.code {
				t.Fatalf("exit=%d want %d stderr=%q", res.code, tc.code, res.stderr)
			}
			if !strings.Contains(res.stderr, tc.want) {
				t.Errorf("stderr %q missing %q", res.stderr, tc.want)
			}
			if !strings.Contains(res.stderr, "hint:") {
				t.Errorf("stderr missing hint: %q", res.stderr)
			}
		})
	}
	if len(fake.reqs()) != before {
		t.Errorf("validation failures sent %d requests", len(fake.reqs())-before)
	}
}

func TestAPIBinaryTextAndErrors(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		switch r.URL.Path {
		case "/nacos/v3/admin/cs/config/export":
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write([]byte("ZIPDATA"))
		case "/nacos/v3/admin/core/state":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("plain text response"))
		case "/nacos/v3/admin/core/namespace/list":
			writeJSON(w, 403, `{"code":10001,"message":"user not found!","data":null}`)
		case "/nacos/v3/admin/core/plugin/list":
			writeJSON(w, 200, `{"code":30000,"message":"boom","data":null}`)
		default:
			okData(w, `{"ok":true}`)
		}
	})
	outFile := filepath.Join(t.TempDir(), "out.zip")
	res := runCLI(t, []string{"--server", serverURL(fake), "api", "GET", "/v3/admin/cs/config/export", "-p", "dataId=x", "-o", outFile})
	if res.code != 0 {
		t.Fatalf("binary -o exit=%d stderr=%s", res.code, res.stderr)
	}
	if strings.TrimSpace(res.stdout) != outFile {
		t.Errorf("stdout = %q", res.stdout)
	}
	data, err := os.ReadFile(outFile)
	if err != nil || string(data) != "ZIPDATA" {
		t.Errorf("file = %q err=%v", data, err)
	}
	// errors are not written to the output file
	errOut := filepath.Join(t.TempDir(), "should-not-exist.zip")
	res = runCLI(t, []string{"--server", serverURL(fake), "api", "GET", "/v3/admin/core/namespace/list", "-o", errOut})
	if res.code != 3 {
		t.Errorf("error with -o: code=%d stderr=%q", res.code, res.stderr)
	}
	if _, err := os.Stat(errOut); err == nil {
		t.Errorf("error response must not be written to -o file")
	}
	// binary without -o is rejected up front via operation metadata
	before := len(fake.reqs())
	res = runCLI(t, []string{"--server", serverURL(fake), "api", "GET", "/v3/admin/cs/config/export"})
	if res.code != 2 || !strings.Contains(res.stderr, "binary response requires -o/--output") {
		t.Errorf("binary without -o: code=%d stderr=%q", res.code, res.stderr)
	}
	if len(fake.reqs()) != before {
		t.Errorf("binary endpoint without -o must not send a request")
	}
	// non-JSON text is written as-is
	res = runCLI(t, []string{"--server", serverURL(fake), "api", "GET", "/v3/admin/core/state"})
	if res.code != 0 || res.stdout != "plain text response" {
		t.Errorf("text output: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
	// auth and business errors map to the unified contract
	res = runCLI(t, []string{"--server", serverURL(fake), "api", "GET", "/v3/admin/core/namespace/list"})
	if res.code != 3 || !strings.Contains(res.stderr, "error: auth: user not found!") || !strings.Contains(res.stderr, "(http=403 nacos_code=10001)") {
		t.Errorf("auth error: code=%d stderr=%q", res.code, res.stderr)
	}
	res = runCLI(t, []string{"--server", serverURL(fake), "api", "GET", "/v3/admin/core/plugin/list"})
	if res.code != 1 || !strings.Contains(res.stderr, "error: business: boom") || !strings.Contains(res.stderr, "(http=200 nacos_code=30000)") {
		t.Errorf("business error: code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestAPIDryRun(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		writeJSON(w, 200, `{"accessToken":"tok","tokenTtl":3600}`)
	})
	home := t.TempDir()
	writeFile(t, home, ".nacos-admin/default.yaml", "server: "+serverURL(fake)+"\nauth:\n  type: nacos\n  username: u\n  password: pw\n", 0o600)
	zip := writeFile(t, t.TempDir(), "s.zip", "ZIPDATA", 0o644)
	res := runCLI(t, []string{"api", "POST", "/v3/admin/cs/config/clone", "-p", "namespaceId=public", "--json", `{"a": 1}`, "--dry-run", "--format", "json"}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("dry-run exit=%d stderr=%s", res.code, res.stderr)
	}
	if len(fake.reqs()) != 0 {
		t.Errorf("dry-run must not send requests, got %d", len(fake.reqs()))
	}
	m := mustJSON(t, res.stdout)
	if m["method"] != "POST" || !strings.Contains(m["url"].(string), "/v3/admin/cs/config/clone") {
		t.Errorf("dry-run = %v", m)
	}
	if q := m["query"].(map[string]any); q["namespaceId"] != "public" {
		t.Errorf("query = %v", q)
	}
	headers := m["headers"].(map[string]any)
	if headers["accessToken"] != "***" || headers["Content-Type"] != "application/json" {
		t.Errorf("headers = %v", headers)
	}
	body := m["body"].(map[string]any)
	if body["a"] != float64(1) {
		t.Errorf("body = %v", body)
	}
	if strings.Contains(res.stdout, "pw") {
		t.Errorf("secret leaked: %s", res.stdout)
	}
	res = runCLI(t, []string{"--server", serverURL(fake), "api", "POST", "/v3/admin/ai/skills/upload", "-F", "file=@" + zip, "--dry-run", "--format", "json"})
	if res.code != 0 {
		t.Fatalf("multipart dry-run exit=%d stderr=%s", res.code, res.stderr)
	}
	m = mustJSON(t, res.stdout)
	body = m["body"].(map[string]any)
	if body["file"] != "@"+zip {
		t.Errorf("multipart dry-run body = %v", body)
	}
	if len(fake.reqs()) != 0 {
		t.Errorf("multipart dry-run sent requests")
	}
}
