package cli

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/devcxl/nacos-admin-cli/internal/client"
)

func TestEmptyResourceIdentifierRejected(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		okData(w, `{}`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nnamespace: prod\n", 0o600)
	for _, args := range [][]string{
		{"namespace", "delete", ""},
		{"namespace", "update", "--id", ""},
		{"namespace", "delete", "   "},
	} {
		res := runCLI(t, args, runOpts{home: home})
		if res.code != 2 {
			t.Errorf("%v: code=%d stderr=%q, want 2", args, res.code, res.stderr)
		}
	}
	if len(fake.reqs()) != 0 {
		t.Errorf("empty identifiers must not send requests, got %d", len(fake.reqs()))
	}
}

func TestPluginConfigWithGlobalConfigFile(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		okData(w, `true`)
	})
	home := t.TempDir()
	cfg := writeFile(t, home, "prod.yaml", "server: "+serverURL(fake)+"\n", 0o600)
	res := runCLI(t, []string{"--config", cfg, "plugin", "config", "set", "auth", "nacos", "--plugin-config", `{"k":"v"}`}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	req := fake.last()
	if req.Method != http.MethodPut || req.Path != "/nacos/v3/admin/core/plugin/config" {
		t.Errorf("req = %s %s", req.Method, req.Path)
	}
	form, _ := url.ParseQuery(req.Body)
	if form.Get("config") != `{"k":"v"}` || form.Get("pluginName") != "nacos" {
		t.Errorf("form = %v", form)
	}
}

func TestDryRunAndVerboseRedactSensitiveParams(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		okData(w, `{}`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\n", 0o600)

	cases := [][]string{
		{"api", "POST", "/v3/admin/ai/skills", "--json", `{"password":"s3cr3t","nested":{"accessToken":"tok-xyz"}}`, "--dry-run"},
		{"api", "GET", "/v3/admin/core/namespace/list", "-q", "password=s3cr3t", "--dry-run"},
		{"api", "POST", "/v3/admin/ai/skills", "-p", "secretKey=s3cr3t", "--dry-run"},
		{"api", "POST", "/v3/admin/ai/skills", "-F", "token=s3cr3t", "--dry-run"},
	}
	for _, args := range cases {
		res := runCLI(t, args, runOpts{home: home})
		if res.code != 0 {
			t.Errorf("%v: code=%d stderr=%q", args, res.code, res.stderr)
			continue
		}
		for _, secret := range []string{"s3cr3t", "tok-xyz"} {
			if strings.Contains(res.stdout, secret) || strings.Contains(res.stderr, secret) {
				t.Errorf("%v: leaked %q in output: %s", args, secret, res.stdout)
			}
		}
		if !strings.Contains(res.stdout, "***") {
			t.Errorf("%v: expected redaction marker in %s", args, res.stdout)
		}
	}
	if len(fake.reqs()) != 0 {
		t.Errorf("dry-run must not send requests")
	}

	// Verbose request log must not print sensitive query values.
	res := runCLI(t, []string{"api", "GET", "/v3/admin/core/namespace/list", "-q", "password=s3cr3t", "--verbose"}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("verbose api: code=%d stderr=%q", res.code, res.stderr)
	}
	if strings.Contains(res.stderr, "s3cr3t") {
		t.Errorf("verbose log leaked secret: %s", res.stderr)
	}
}

func TestAPIPathValidationRejectsAmbiguousPaths(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		okData(w, `{}`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\n", 0o600)
	bad := []string{
		"/v3/admin/../core/namespace/list",
		"/v3/admin/%2e%2e/core/namespace/list",
		"/v3/admin/..%2fcore/namespace/list",
		"/v3/admin//core/namespace/list",
		"/v3/admin/core/namespace/list#frag",
		"/v3/admin/core/namespace/../../core/x",
		"/v2/core/namespace/list",
	}
	for _, p := range bad {
		res := runCLI(t, []string{"api", "GET", p}, runOpts{home: home})
		if res.code != 2 {
			t.Errorf("path %q: code=%d stderr=%q, want 2", p, res.code, res.stderr)
		}
	}
	if len(fake.reqs()) != 0 {
		t.Errorf("invalid paths must not send requests, got %d", len(fake.reqs()))
	}
}

func TestRedirectsNotFollowedAcrossOrigins(t *testing.T) {
	target := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		okData(w, `{}`)
	})
	source := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		http.Redirect(w, r, serverURL(target)+"/nacos/v3/admin/core/namespace/list", http.StatusFound)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(source)+"\nauth:\n  type: token\n  token: secret-token\n", 0o600)
	res := runCLI(t, []string{"namespace", "list"}, runOpts{home: home})
	if res.code == 0 {
		t.Errorf("redirect should not be treated as success: %s", res.stdout)
	}
	if len(target.reqs()) != 0 {
		t.Errorf("credentials must not follow cross-origin redirect, target saw %d requests", len(target.reqs()))
	}
}

func TestAliyunSPASSignsFormParamsForWrite(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		okData(w, `true`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: aliyun\n  accessKey: ak\n  secretKey: sk\n", 0o600)
	res := runCLI(t, []string{"config", "publish", "my-data", "--group", "G", "--content", "v=1"}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	req := fake.last()
	ts := req.Header.Get("timeStamp")
	want := client.SignSpas("sk", client.SignData("public", "G", ts))
	if got := req.Header.Get("Spas-Signature"); got != want {
		t.Errorf("signature = %q, want %q (groupName from form body)", got, want)
	}
}

func TestAllPagesFailsWhenIncomplete(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		page := r.URL.Query().Get("pageNo")
		writeJSON(w, 200, fmt.Sprintf(`{"code":0,"data":{"totalCount":100000,"pageNumber":%s,"pageItems":[{"name":"x"}]}}`, page))
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\n", 0o600)
	res := runCLI(t, []string{"skill", "list", "--all", "--page-size", "1"}, runOpts{home: home})
	if res.code == 0 || !strings.Contains(res.stderr, "pagination exceeded") {
		t.Errorf("expected pagination limit error, code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestAllPagesRejectsRepeatedPage(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		writeJSON(w, 200, `{"code":0,"data":{"totalCount":5,"pageNumber":1,"pageItems":[{"name":"x"}]}}`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\n", 0o600)
	res := runCLI(t, []string{"skill", "list", "--all", "--page-size", "1"}, runOpts{home: home})
	if res.code == 0 || !strings.Contains(res.stderr, "duplicate pages") {
		t.Errorf("expected duplicate page error, code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestDynamicTokenRedactedFromErrors(t *testing.T) {
	const dyn = "dyn-token-987654321"
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		switch r.URL.Path {
		case "/nacos/v3/auth/user/login":
			writeJSON(w, 200, `{"accessToken":"`+dyn+`","tokenTtl":3600}`)
		case "/nacos/v3/admin/core/namespace/list":
			writeJSON(w, 500, `{"code":50000,"message":"boom `+dyn+`","data":"`+dyn+`"}`)
		default:
			writeJSON(w, 404, `{}`)
		}
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: nacos\n  username: nacos\n  password: pw\n", 0o600)
	res := runCLI(t, []string{"namespace", "list"}, runOpts{home: home, env: map[string]string{"XDG_CACHE_HOME": t.TempDir()}})
	if res.code == 0 {
		t.Fatalf("expected failure")
	}
	if strings.Contains(res.stderr, dyn) {
		t.Errorf("dynamic token leaked in stderr: %s", res.stderr)
	}
}

func TestStatusAnonymousSkipsBrokenAuth(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.URL.Path == "/nacos/v3/auth/user/login" {
			writeJSON(w, 401, `{"code":403,"message":"bad creds"}`)
			return
		}
		okData(w, `{"status":"UP"}`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: nacos\n  username: nacos\n  password: wrong\n", 0o600)
	for _, args := range [][]string{{"status"}, {"status", "liveness"}, {"status", "readiness"}} {
		res := runCLI(t, args, runOpts{home: home, env: map[string]string{"XDG_CACHE_HOME": t.TempDir()}})
		if res.code != 0 {
			t.Errorf("%v: code=%d stderr=%q", args, res.code, res.stderr)
		}
	}
	for _, req := range fake.reqs() {
		if req.Path == "/nacos/v3/auth/user/login" {
			t.Errorf("public status endpoint must not trigger login")
		}
		if req.Header.Get("accessToken") != "" {
			t.Errorf("public status endpoint must not send accessToken")
		}
	}
}

func TestErrorContractSingleLineAndStableCategory(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		writeJSON(w, 500, `{"code":50000,"message":"line1\nline2\tx","data":"detail"}`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: token\n  token: a\n", 0o600)
	res := runCLI(t, []string{"namespace", "list"}, runOpts{home: home})
	if res.code != 1 {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	lines := strings.Split(strings.TrimRight(res.stderr, "\n"), "\n")
	if len(lines) > 2 {
		t.Errorf("error output must stay one line per field, got %q", res.stderr)
	}
	if !strings.HasPrefix(lines[0], "error: business: ") {
		t.Errorf("category must survive short-secret redaction: %q", lines[0])
	}
}

func TestAPIMixedParamsKeepOrder(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		okData(w, `{}`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\n", 0o600)
	res := runCLI(t, []string{"api", "GET", "/v3/admin/core/namespace/list", "-p", "a=1", "-q", "a=2"}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if got := fake.last().Query; got != "a=1&a=2" {
		t.Errorf("query = %q, want a=1&a=2", got)
	}
}

func TestConditionalRequiredFlags(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		okData(w, `{}`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\n", 0o600)
	cases := [][]string{
		{"agent", "version", "get", "my-agent"},
		{"agent", "draft", "update", "my-agent", "--version", "1.0.0"},
		{"config", "gray", "publish", "d", "--group", "G", "--content", "C", "--gray-name", "b", "--gray-version", "v1"},
		{"skill", "draft", "create", "my-skill"},
	}
	for _, args := range cases {
		res := runCLI(t, args, runOpts{home: home})
		if res.code != 2 {
			t.Errorf("%v: code=%d stderr=%q, want 2", args, res.code, res.stderr)
		}
	}
	if len(fake.reqs()) != 0 {
		t.Errorf("validation failures must not send requests, got %d", len(fake.reqs()))
	}
}

func TestTokenStdinOverridesProfileAuth(t *testing.T) {
	var seen string
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.URL.Path == "/nacos/v3/auth/user/login" {
			writeJSON(w, 500, `{"code":500,"message":"login must not happen"}`)
			return
		}
		seen = r.Header.Get("accessToken")
		okData(w, `[]`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: nacos\n  username: nacos\n  password: pw\n", 0o600)
	res := runCLI(t, []string{"--token-stdin", "namespace", "list"}, runOpts{home: home, stdin: "explicit-token\n"})
	if res.code != 0 || seen != "explicit-token" {
		t.Fatalf("code=%d seen=%q stderr=%q", res.code, seen, res.stderr)
	}
}
