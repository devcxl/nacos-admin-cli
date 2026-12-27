package cli

import (
	"net/http"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	res := runCLI(t, []string{"version"})
	if res.code != 0 {
		t.Fatalf("exit = %d, stderr=%s", res.code, res.stderr)
	}
	if strings.TrimSpace(res.stdout) != "nacos-admin test" {
		t.Fatalf("stdout = %q", res.stdout)
	}
	if app := New(""); app.Version != "dev" {
		t.Fatalf("empty version = %q, want dev", app.Version)
	}
}

func TestStatusDefaultAndFormats(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.URL.Path != "/nacos/v3/admin/core/state" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		okData(w, `{"version":"3.3.0","auth_enabled":"false","startup_mode":"standalone"}`)
	})
	base := []string{"--server", serverURL(fake), "status"}

	res := runCLI(t, base)
	if res.code != 0 {
		t.Fatalf("exit=%d stderr=%s", res.code, res.stderr)
	}
	wantToon := "auth_enabled: \"false\"\nstartup_mode: standalone\nversion: 3.3.0\n"
	if res.stdout != wantToon {
		t.Errorf("toon stdout = %q, want %q", res.stdout, wantToon)
	}
	if got := fake.last().Header.Get("accessToken"); got != "" {
		t.Errorf("status must not send accessToken, got %q", got)
	}

	res = runCLI(t, append(base, "--format", "json"))
	if res.code != 0 {
		t.Fatalf("json exit=%d stderr=%s", res.code, res.stderr)
	}
	if strings.TrimSpace(res.stdout) != `{"version":"3.3.0","auth_enabled":"false","startup_mode":"standalone"}` {
		t.Errorf("json stdout = %q", res.stdout)
	}

	res = runCLI(t, append(base, "--format", "yaml"))
	if res.code != 0 {
		t.Fatalf("yaml exit=%d stderr=%s", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, "auth_enabled: \"false\"") && !strings.Contains(res.stdout, "auth_enabled: false") {
		t.Errorf("yaml stdout = %q", res.stdout)
	}

	res = runCLI(t, append(base, "--format", "table"))
	if res.code != 0 {
		t.Fatalf("table exit=%d stderr=%s", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, "key") || !strings.Contains(res.stdout, "value") || !strings.Contains(res.stdout, "version") {
		t.Errorf("table stdout = %q", res.stdout)
	}
}

func TestStatusLivenessReadiness(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		switch r.URL.Path {
		case "/nacos/v3/admin/core/state/liveness":
			okData(w, `"ok"`)
		case "/nacos/v3/admin/core/state/readiness":
			okData(w, `"ok"`)
		case "/nacos/v3/admin/core/state":
			okData(w, `{"version":"x"}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})
	for _, args := range [][]string{
		{"--server", serverURL(fake), "status", "liveness"},
		{"--server", serverURL(fake), "status", "readiness"},
		{"--server", serverURL(fake), "status", "cluster"},
	} {
		res := runCLI(t, args)
		if res.code != 0 {
			t.Fatalf("%v exit=%d stderr=%s", args, res.code, res.stderr)
		}
	}
	if got := fake.reqs(); len(got) != 3 {
		t.Fatalf("requests = %d", len(got))
	}
	if fake.reqs()[0].Path != "/nacos/v3/admin/core/state/liveness" || fake.reqs()[1].Path != "/nacos/v3/admin/core/state/readiness" || fake.reqs()[2].Path != "/nacos/v3/admin/core/state" {
		t.Errorf("paths = %v", []string{fake.reqs()[0].Path, fake.reqs()[1].Path, fake.reqs()[2].Path})
	}
	res := runCLI(t, []string{"--server", serverURL(fake), "status", "liveness"})
	if res.stdout != "ok\n" {
		t.Errorf("liveness toon = %q", res.stdout)
	}
	res = runCLI(t, []string{"--server", serverURL(fake), "status", "bogus"})
	if res.code != 2 || !strings.Contains(res.stderr, "invalid <cluster>") {
		t.Errorf("bogus status: code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestStatusNullDataSilent(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		writeJSON(w, 200, `{"code":0,"message":"success","data":null}`)
	})
	res := runCLI(t, []string{"--server", serverURL(fake), "status"})
	if res.code != 0 || res.stdout != "" {
		t.Fatalf("code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
}

func TestSelectProjection(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		okData(w, `{"a":{"b":{"c":1,"d":2},"x":3},"items":[{"name":"n1","v":1},{"name":"n2","v":2}]}`)
	})
	res := runCLI(t, []string{"--server", serverURL(fake), "status", "--select", "a.b.c,items.name", "--format", "json"})
	if res.code != 0 {
		t.Fatalf("exit=%d stderr=%s", res.code, res.stderr)
	}
	if strings.TrimSpace(res.stdout) != `{"a":{"b":{"c":1}},"items":[{"name":"n1"},{"name":"n2"}]}` {
		t.Errorf("projected = %q", res.stdout)
	}
	res = runCLI(t, []string{"--server", serverURL(fake), "status", "--select", "a.b.c"})
	if res.code != 0 || res.stdout != "a:\n  b:\n    c: 1\n" {
		t.Errorf("toon projected = %q (code %d, stderr %s)", res.stdout, res.code, res.stderr)
	}
	res = runCLI(t, []string{"--server", serverURL(fake), "status", "--select", "a..b"})
	if res.code != 2 || !strings.Contains(res.stderr, "invalid --select path") {
		t.Errorf("invalid select: code=%d stderr=%q", res.code, res.stderr)
	}
	res = runCLI(t, []string{"--server", serverURL(fake), "status", "--select", "a", "--format", "table"})
	if res.code != 2 || !strings.Contains(res.stderr, "--select cannot be combined") {
		t.Errorf("select+table: code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestErrorsAndExitCodes(t *testing.T) {
	type fakeMode string
	newServer := func(mode fakeMode) *fakeNacos {
		return newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
			switch mode {
			case "business":
				writeJSON(w, 200, `{"code":30000,"message":"something broke","data":null}`)
			case "http500":
				writeJSON(w, 500, `{"code":30000,"message":"server exploded","data":null}`)
			case "auth":
				writeJSON(w, 403, `{"code":10001,"message":"user not found!","data":null}`)
			case "plain403":
				w.Header().Set("Content-Type", "text/plain")
				w.WriteHeader(403)
				_, _ = w.Write([]byte("forbidden plain"))
			default:
				okData(w, `{"ok":true}`)
			}
		})
	}
	tests := []struct {
		name     string
		mode     fakeMode
		args     func(url string) []string
		code     int
		contains []string
	}{
		{"business", "business", func(u string) []string { return []string{"--server", u, "status", "--format", "json"} }, 1, []string{"error: business: something broke", "(http=200 nacos_code=30000)"}},
		{"http500", "http500", func(u string) []string { return []string{"--server", u, "status"} }, 1, []string{"error: business: server exploded", "http=500"}},
		{"auth", "auth", func(u string) []string { return []string{"--server", u, "status"} }, 3, []string{"error: auth: user not found!", "nacos_code=10001", "hint:"}},
		{"plain403", "plain403", func(u string) []string { return []string{"--server", u, "status"} }, 3, []string{"error: auth: forbidden plain", "http=403"}},
		{"unknown format", "", func(u string) []string { return []string{"--server", u, "status", "--format", "xml"} }, 2, []string{`error: usage: unknown output format "xml"`, "hint:"}},
		{"unknown command", "", func(u string) []string { return []string{"bogus"} }, 2, []string{"error: usage: unknown command", "hint:"}},
		{"unknown flag", "", func(u string) []string { return []string{"--server", u, "status", "--nope"} }, 2, []string{"error: usage: unknown flag"}},
		{"missing arg", "", func(u string) []string { return []string{"--server", u, "config", "get"} }, 2, []string{"error: usage: missing required argument <dataId>", "hint: usage: nacos-admin config get <dataId> [flags]", "example: nacos-admin config get my-data"}},
		{"missing required flag", "", func(u string) []string { return []string{"--server", u, "config", "history", "get", "my-data"} }, 2, []string{"error: usage: missing required flag --nid", "example: nacos-admin config history get my-data --group DEFAULT_GROUP --nid 123"}},
		{"no server", "", func(u string) []string { return []string{"status"} }, 2, []string{"error: usage: no server configured", "hint: set --server"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := newServer(tc.mode)
			res := runCLI(t, tc.args(serverURL(fake)))
			if res.code != tc.code {
				t.Fatalf("exit=%d want %d stderr=%q", res.code, tc.code, res.stderr)
			}
			for _, c := range tc.contains {
				if !strings.Contains(res.stderr, c) {
					t.Errorf("stderr %q missing %q", res.stderr, c)
				}
			}
			if res.stdout != "" {
				t.Errorf("stdout should be empty on error, got %q", res.stdout)
			}
			if !strings.HasPrefix(res.stderr, "error: ") {
				t.Errorf("stderr should start with error: but got %q", res.stderr)
			}
		})
	}
}

func TestNetworkErrorExitCode(t *testing.T) {
	// Reserve and immediately close a listener so the connection is refused.
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {})
	url := serverURL(fake)
	fake.server.Close()
	res := runCLI(t, []string{"--server", url, "--timeout", "2s", "status"})
	if res.code != 4 {
		t.Fatalf("exit=%d want 4, stderr=%q", res.code, res.stderr)
	}
	if !strings.Contains(res.stderr, "error: network:") || !strings.Contains(res.stderr, "hint:") {
		t.Errorf("stderr = %q", res.stderr)
	}
}

func TestVerboseRedactsSecrets(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.URL.Path == "/nacos/v3/auth/user/login" {
			writeJSON(w, 200, `{"accessToken":"secret-token-123","tokenTtl":3600}`)
			return
		}
		okData(w, `[]`)
	})
	home := t.TempDir()
	writeFile(t, home, ".nacos-admin/default.yaml", "server: "+serverURL(fake)+"\nauth:\n  type: nacos\n  username: admin\n  password: super-secret-pw\n", 0o600)
	res := runCLI(t, []string{"--verbose", "namespace", "list"}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("exit=%d stderr=%s", res.code, res.stderr)
	}
	if !strings.Contains(res.stderr, "verbose: > GET") {
		t.Errorf("verbose stderr = %q", res.stderr)
	}
	if strings.Contains(res.stderr, "secret-token-123") || strings.Contains(res.stderr, "super-secret-pw") {
		t.Errorf("secret leaked in verbose output: %q", res.stderr)
	}
}

func TestHelpAndDryRun(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		okData(w, `{}`)
	})
	res := runCLI(t, []string{"config", "get", "--help"})
	if res.code != 0 {
		t.Fatalf("help exit=%d stderr=%s", res.code, res.stderr)
	}
	for _, want := range []string{"[read]", "3.1 GET /v3/admin/cs/config", "用法:", "位置参数:", "<dataId>", "选项:", "--group", "示例:", "全局选项:"} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("help missing %q:\n%s", want, res.stdout)
		}
	}
	res = runCLI(t, []string{"config", "--help"})
	if res.code != 0 {
		t.Fatalf("group help exit=%d", res.code)
	}
	for _, want := range []string{"[read]", "[write]", "[delete]", "history", "gray"} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("group help missing %q:\n%s", want, res.stdout)
		}
	}
	// Dry run must not send a request and must print the structured request.
	res = runCLI(t, []string{"--server", serverURL(fake), "config", "delete", "my-data", "--group", "G", "--dry-run", "--format", "json"})
	if res.code != 0 {
		t.Fatalf("dry-run exit=%d stderr=%s", res.code, res.stderr)
	}
	if len(fake.reqs()) != 0 {
		t.Errorf("dry-run sent %d requests", len(fake.reqs()))
	}
	m := mustJSON(t, res.stdout)
	if m["method"] != "DELETE" || !strings.Contains(m["url"].(string), "/v3/admin/cs/config?") {
		t.Errorf("dry-run object = %v", m)
	}
	q := m["query"].(map[string]any)
	if q["dataId"] != "my-data" || q["groupName"] != "G" || q["namespaceId"] != "public" {
		t.Errorf("dry-run query = %v", q)
	}
	if _, ok := m["headers"].(map[string]any); !ok {
		t.Errorf("dry-run missing headers: %v", m)
	}
	if _, ok := m["body"]; !ok {
		t.Errorf("dry-run missing body key: %v", m)
	}
}

func TestDryRunRedactsAuthHeaders(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		writeJSON(w, 200, `{"accessToken":"tok-abc","tokenTtl":3600}`)
	})
	home := t.TempDir()
	writeFile(t, home, ".nacos-admin/default.yaml", "server: "+serverURL(fake)+"\nauth:\n  type: nacos\n  username: admin\n  password: pw-secret\n", 0o600)
	res := runCLI(t, []string{"namespace", "list", "--dry-run", "--format", "json"}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("exit=%d stderr=%s", res.code, res.stderr)
	}
	if len(fake.reqs()) != 0 {
		t.Errorf("dry-run triggered login request: %v", fake.reqs())
	}
	m := mustJSON(t, res.stdout)
	headers := m["headers"].(map[string]any)
	if headers["accessToken"] != "***" {
		t.Errorf("headers = %v", headers)
	}
	if strings.Contains(res.stdout, "pw-secret") || strings.Contains(res.stdout, "tok-abc") {
		t.Errorf("secret leaked: %s", res.stdout)
	}
}
