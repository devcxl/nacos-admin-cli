package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/devcxl/nacos-admin-cli/internal/client"
)

func writeProfile(t *testing.T, home, name, content string, mode os.FileMode) string {
	t.Helper()
	return writeFile(t, home, filepath.Join(".nacos-admin", name+".yaml"), content, mode)
}

func TestProfilePriorityAndConfigFlag(t *testing.T) {
	home := t.TempDir()
	writeProfile(t, home, "default", "server: http://profile.example:8848\nnamespace: prof-ns\n", 0o600)
	writeProfile(t, home, "other", "server: http://other.example:8848\nnamespace: other-ns\n", 0o600)
	writeProfile(t, home, "explicit", "server: http://explicit.example:8848\n", 0o600)
	writeFile(t, home, ".nacos-admin/current", "default\n", 0o600)
	configFile := writeFile(t, t.TempDir(), "single.yaml", "server: http://config-file.example:8848\nnamespace: file-ns\n", 0o600)

	dry := func(opts runOpts, extra ...string) map[string]any {
		args := append([]string{"config", "get", "my-data", "--group", "G", "--dry-run", "--format", "json"}, extra...)
		res := runCLI(t, args, opts)
		if res.code != 0 {
			t.Fatalf("dry-run exit=%d stderr=%s", res.code, res.stderr)
		}
		return mustJSON(t, res.stdout)
	}

	// profile only
	m := dry(runOpts{home: home})
	if !strings.Contains(m["url"].(string), "profile.example") || m["query"].(map[string]any)["namespaceId"] != "prof-ns" {
		t.Errorf("profile only: %v", m)
	}
	// env overrides profile
	m = dry(runOpts{home: home, env: map[string]string{"NACOS_ADMIN_SERVER": "http://env.example:8848", "NACOS_ADMIN_NAMESPACE": "env-ns"}})
	if !strings.Contains(m["url"].(string), "env.example") || m["query"].(map[string]any)["namespaceId"] != "env-ns" {
		t.Errorf("env overrides: %v", m)
	}
	// flag overrides env
	m = dry(runOpts{home: home, env: map[string]string{"NACOS_ADMIN_SERVER": "http://env.example:8848"}}, "--server", "http://flag.example:8848", "-n", "flag-ns")
	if !strings.Contains(m["url"].(string), "flag.example") || m["query"].(map[string]any)["namespaceId"] != "flag-ns" {
		t.Errorf("flag overrides: %v", m)
	}
	// profile selection: env NACOS_ADMIN_PROFILE then --profile flag
	m = dry(runOpts{home: home, env: map[string]string{"NACOS_ADMIN_PROFILE": "other"}})
	if !strings.Contains(m["url"].(string), "other.example") || m["query"].(map[string]any)["namespaceId"] != "other-ns" {
		t.Errorf("env profile: %v", m)
	}
	m = dry(runOpts{home: home, env: map[string]string{"NACOS_ADMIN_PROFILE": "other"}}, "--profile", "explicit")
	if !strings.Contains(m["url"].(string), "explicit.example") {
		t.Errorf("flag profile: %v", m)
	}
	// --config ignores profiles
	m = dry(runOpts{home: home}, "--config", configFile)
	if !strings.Contains(m["url"].(string), "config-file.example") || m["query"].(map[string]any)["namespaceId"] != "file-ns" {
		t.Errorf("--config: %v", m)
	}
	// NACOS_ADMIN_CONFIG env
	m = dry(runOpts{home: home, env: map[string]string{"NACOS_ADMIN_CONFIG": configFile}})
	if !strings.Contains(m["url"].(string), "config-file.example") {
		t.Errorf("NACOS_ADMIN_CONFIG: %v", m)
	}
	// missing explicit profile
	res := runCLI(t, []string{"--profile", "nope", "namespace", "list", "--dry-run"}, runOpts{home: home})
	if res.code != 2 || !strings.Contains(res.stderr, "profile not found: nope") {
		t.Errorf("missing profile: code=%d stderr=%q", res.code, res.stderr)
	}
	// missing config file
	res = runCLI(t, []string{"--config", "/no/such/file.yaml", "namespace", "list", "--dry-run"}, runOpts{home: home})
	if res.code != 2 || !strings.Contains(res.stderr, "config file not found") {
		t.Errorf("missing config: code=%d stderr=%q", res.code, res.stderr)
	}
	// invalid timeout
	res = runCLI(t, []string{"--server", "http://x:8848", "--timeout", "nope", "namespace", "list", "--dry-run"}, runOpts{home: home})
	if res.code != 2 || !strings.Contains(res.stderr, "invalid timeout") {
		t.Errorf("invalid timeout: code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestProfileCommands(t *testing.T) {
	home := t.TempDir()
	writeProfile(t, home, "dev", "server: http://dev.example:8848\nnamespace: dev\nauth:\n  username: u\n  password: secret-pw\n  accessKey: ak\n  secretKey: sk\n", 0o600)
	writeProfile(t, home, "prod", "server: http://prod.example:8848\nnamespace: prod\nauth:\n  type: token\n  token: tok-secret\n", 0o644)
	writeFile(t, home, ".nacos-admin/current", "dev\n", 0o600)

	res := runCLI(t, []string{"profile", "list"}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("list exit=%d stderr=%s", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, "dev") || !strings.Contains(res.stdout, "prod") || !strings.Contains(res.stdout, "current") || !strings.Contains(res.stdout, "true") {
		t.Errorf("profile list toon = %q", res.stdout)
	}
	res = runCLI(t, []string{"profile", "list", "--format", "json"}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("list json exit=%d stderr=%s", res.code, res.stderr)
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(res.stdout), &rows); err != nil {
		t.Fatalf("profile list json: %v (%q)", err, res.stdout)
	}
	if len(rows) != 2 || rows[0]["name"] != "dev" || rows[0]["current"] != true || rows[1]["current"] != false {
		t.Errorf("rows = %v", rows)
	}

	res = runCLI(t, []string{"profile", "show", "--format", "json"}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("show exit=%d stderr=%s", res.code, res.stderr)
	}
	m := mustJSON(t, res.stdout)
	auth := m["auth"].(map[string]any)
	if auth["password"] != "***" || auth["accessKey"] != "***" || auth["secretKey"] != "***" {
		t.Errorf("show not sanitized: %v", auth)
	}
	if strings.Contains(res.stdout, "secret-pw") || strings.Contains(res.stdout, "ak") && strings.Contains(res.stdout, `"ak"`) {
		t.Errorf("show leaked credentials: %s", res.stdout)
	}
	if m["server"] != "http://dev.example:8848" || m["namespace"] != "dev" {
		t.Errorf("show = %v", m)
	}

	res = runCLI(t, []string{"profile", "show", "prod", "--format", "json"}, runOpts{home: home})
	if res.code != 0 || !strings.Contains(res.stdout, `"token":"***"`) || strings.Contains(res.stdout, "tok-secret") {
		t.Errorf("show prod: code=%d stdout=%s stderr=%s", res.code, res.stdout, res.stderr)
	}
	if !strings.Contains(res.stderr, "warning:") || !strings.Contains(res.stderr, "0644") {
		t.Errorf("expected permission warning, stderr=%q", res.stderr)
	}

	res = runCLI(t, []string{"profile", "show", "missing"}, runOpts{home: home})
	if res.code != 2 || !strings.Contains(res.stderr, "profile not found: missing") {
		t.Errorf("show missing: code=%d stderr=%q", res.code, res.stderr)
	}

	res = runCLI(t, []string{"profile", "use", "prod"}, runOpts{home: home})
	if res.code != 0 || res.stdout != "" {
		t.Fatalf("use: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
	if got := runCLI(t, []string{"profile", "list", "--format", "json"}, runOpts{home: home}); !strings.Contains(got.stdout, `"name":"prod","current":true`) && !strings.Contains(got.stdout, `"current":true,"name":"prod"`) {
		t.Errorf("after use: %s", got.stdout)
	}
	res = runCLI(t, []string{"profile", "use", "nope"}, runOpts{home: home})
	if res.code != 2 || !strings.Contains(res.stderr, "profile not found: nope") {
		t.Errorf("use missing: code=%d stderr=%q", res.code, res.stderr)
	}
	res = runCLI(t, []string{"profile", "list", "--format", "table"}, runOpts{home: home})
	if res.code != 0 || !strings.Contains(res.stdout, "name") || !strings.Contains(res.stdout, "current") || !strings.Contains(res.stdout, "dev") || !strings.Contains(res.stdout, "prod") {
		t.Errorf("profile table: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
	// --config makes show read the single file
	cfg := writeFile(t, t.TempDir(), "single.yaml", "server: http://single.example\n", 0o600)
	res = runCLI(t, []string{"--config", cfg, "profile", "show", "--format", "json"}, runOpts{home: home})
	if res.code != 0 || !strings.Contains(res.stdout, "single.example") {
		t.Errorf("show --config: code=%d stdout=%s stderr=%s", res.code, res.stdout, res.stderr)
	}
}

type authFakeState struct {
	mu         sync.Mutex
	logins     int
	apiCalls   int
	tokens     []string
	valid      map[string]bool
	loginBody  string
	loginCode  int
	loginCT    string
	failFirst  bool
	always403  bool
	ttl        int
	seenHeader []string
}

func newAuthFake(t *testing.T, st *authFakeState) *fakeNacos {
	return newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		st.mu.Lock()
		defer st.mu.Unlock()
		switch r.URL.Path {
		case "/nacos/v3/auth/user/login":
			st.logins++
			_ = r.ParseForm()
			if st.loginCode != 0 {
				w.Header().Set("Content-Type", st.loginCT)
				w.WriteHeader(st.loginCode)
				_, _ = w.Write([]byte(st.loginBody))
				return
			}
			tok := fmt.Sprintf("tok-%d", st.logins)
			if len(st.tokens) >= st.logins {
				tok = st.tokens[st.logins-1]
			}
			ttl := st.ttl
			if ttl == 0 {
				ttl = 18000
			}
			writeJSON(w, 200, fmt.Sprintf(`{"accessToken":%q,"tokenTtl":%d}`, tok, ttl))
		case "/nacos/v3/admin/core/namespace/list":
			st.apiCalls++
			h := r.Header.Get("accessToken")
			st.seenHeader = append(st.seenHeader, h)
			if st.always403 || (st.failFirst && st.apiCalls == 1) {
				writeJSON(w, 403, `{"code":10001,"message":"token invalid","data":null}`)
				return
			}
			if st.valid != nil && !st.valid[h] {
				writeJSON(w, 403, `{"code":10001,"message":"token invalid","data":null}`)
				return
			}
			okData(w, `[{"namespace":"public"}]`)
		default:
			writeJSON(w, 404, `{"code":404,"message":"not found","data":null}`)
		}
	})
}

func TestNacosAuthLoginCacheAndExpiry(t *testing.T) {
	st := &authFakeState{valid: map[string]bool{"tok-1": true}}
	fake := newAuthFake(t, st)
	home := t.TempDir()
	cache := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: nacos\n  username: admin\n  password: pw\n", 0o600)
	opts := runOpts{home: home, env: map[string]string{"XDG_CACHE_HOME": cache}}

	res := runCLI(t, []string{"namespace", "list"}, opts)
	if res.code != 0 {
		t.Fatalf("exit=%d stderr=%s", res.code, res.stderr)
	}
	if st.logins != 1 || st.apiCalls != 1 || st.seenHeader[0] != "tok-1" {
		t.Errorf("logins=%d apiCalls=%d headers=%v", st.logins, st.apiCalls, st.seenHeader)
	}
	entries, err := os.ReadDir(filepath.Join(cache, "nacos-admin"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("cache entries = %v, err=%v", entries, err)
	}
	info, _ := os.Stat(filepath.Join(cache, "nacos-admin", entries[0].Name()))
	if info.Mode().Perm() != 0o600 {
		t.Errorf("cache file mode = %o, want 0600", info.Mode().Perm())
	}
	raw, _ := os.ReadFile(filepath.Join(cache, "nacos-admin", entries[0].Name()))
	var entry map[string]any
	if err := json.Unmarshal(raw, &entry); err != nil || entry["token"] != "tok-1" {
		t.Errorf("cache content = %s", raw)
	}
	if _, ok := entry["expiresAt"]; !ok {
		t.Errorf("cache missing expiresAt: %s", raw)
	}

	// Second run reuses the cached token.
	res = runCLI(t, []string{"namespace", "list"}, opts)
	if res.code != 0 || st.logins != 1 || st.apiCalls != 2 {
		t.Errorf("second run: code=%d logins=%d apiCalls=%d stderr=%s", res.code, st.logins, st.apiCalls, res.stderr)
	}

	// Tokens with less than 60s remaining are refreshed automatically.
	st2 := &authFakeState{ttl: 30}
	fake2 := newAuthFake(t, st2)
	home2 := t.TempDir()
	cache2 := t.TempDir()
	writeProfile(t, home2, "default", "server: "+serverURL(fake2)+"\nauth:\n  type: nacos\n  username: admin\n  password: pw\n", 0o600)
	opts2 := runOpts{home: home2, env: map[string]string{"XDG_CACHE_HOME": cache2}}
	_ = runCLI(t, []string{"namespace", "list"}, opts2)
	_ = runCLI(t, []string{"namespace", "list"}, opts2)
	if st2.logins != 2 {
		t.Errorf("short ttl should relogin each run, logins=%d", st2.logins)
	}
}

func TestNacosAuth403RefreshRetry(t *testing.T) {
	st := &authFakeState{failFirst: true}
	fake := newAuthFake(t, st)
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: nacos\n  username: admin\n  password: pw\n", 0o600)
	res := runCLI(t, []string{"namespace", "list"}, runOpts{home: home, env: map[string]string{"XDG_CACHE_HOME": t.TempDir()}})
	if res.code != 0 {
		t.Fatalf("exit=%d stderr=%s", res.code, res.stderr)
	}
	if st.logins != 2 || st.apiCalls != 2 || st.seenHeader[0] != "tok-1" || st.seenHeader[1] != "tok-2" {
		t.Errorf("logins=%d apiCalls=%d headers=%v", st.logins, st.apiCalls, st.seenHeader)
	}

	// Still 403 after refresh: report auth error, retry exactly once.
	st2 := &authFakeState{always403: true}
	fake2 := newAuthFake(t, st2)
	home2 := t.TempDir()
	writeProfile(t, home2, "default", "server: "+serverURL(fake2)+"\nauth:\n  type: nacos\n  username: admin\n  password: pw\n", 0o600)
	res = runCLI(t, []string{"namespace", "list"}, runOpts{home: home2, env: map[string]string{"XDG_CACHE_HOME": t.TempDir()}})
	if res.code != 3 {
		t.Fatalf("exit=%d want 3, stderr=%q", res.code, res.stderr)
	}
	if st2.logins != 2 || st2.apiCalls != 2 {
		t.Errorf("retry must happen once: logins=%d apiCalls=%d", st2.logins, st2.apiCalls)
	}
	if !strings.Contains(res.stderr, "error: auth: token invalid") || !strings.Contains(res.stderr, "(http=403 nacos_code=10001)") || !strings.Contains(res.stderr, "hint:") {
		t.Errorf("stderr = %q", res.stderr)
	}
}

func TestNacosLoginFailures(t *testing.T) {
	st := &authFakeState{loginCode: 403, loginCT: "text/plain", loginBody: "unknown user!"}
	fake := newAuthFake(t, st)
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: nacos\n  username: admin\n  password: bad\n", 0o600)
	res := runCLI(t, []string{"namespace", "list"}, runOpts{home: home})
	if res.code != 3 || !strings.Contains(res.stderr, "error: auth: unknown user!") || !strings.Contains(res.stderr, "(http=403)") {
		t.Errorf("plain 403 login: code=%d stderr=%q", res.code, res.stderr)
	}
	if !strings.Contains(res.stderr, "hint:") {
		t.Errorf("missing hint: %q", res.stderr)
	}

	st = &authFakeState{loginCode: 200, loginCT: "application/json", loginBody: `{"code":23000,"message":"Login is not supported by this auth plugin","data":null}`}
	fake = newAuthFake(t, st)
	home = t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: nacos\n  username: admin\n  password: pw\n", 0o600)
	res = runCLI(t, []string{"namespace", "list"}, runOpts{home: home})
	if res.code != 3 || !strings.Contains(res.stderr, "nacos_code=23000") || !strings.Contains(res.stderr, "oidc or token") {
		t.Errorf("code 23000: code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestAuthNoneAndToken(t *testing.T) {
	st := &authFakeState{valid: map[string]bool{"static-token": true}}
	fake := newAuthFake(t, st)
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: token\n  token: static-token\n", 0o600)
	res := runCLI(t, []string{"namespace", "list"}, runOpts{home: home})
	if res.code != 0 || st.logins != 0 || st.seenHeader[0] != "static-token" {
		t.Errorf("token auth: code=%d logins=%d headers=%v stderr=%s", res.code, st.logins, st.seenHeader, res.stderr)
	}

	// auth.type none: no auth header, and 403 hints that the server may require auth.
	st2 := &authFakeState{always403: true}
	fake2 := newAuthFake(t, st2)
	home2 := t.TempDir()
	writeProfile(t, home2, "default", "server: "+serverURL(fake2)+"\n", 0o600)
	res = runCLI(t, []string{"namespace", "list"}, runOpts{home: home2})
	if res.code != 3 || st2.seenHeader[0] != "" {
		t.Errorf("none auth: code=%d headers=%v stderr=%s", res.code, st2.seenHeader, res.stderr)
	}
	if !strings.Contains(res.stderr, "authentication enabled") {
		t.Errorf("none auth hint = %q", res.stderr)
	}
}

func TestCredentialFlagsAndWarnings(t *testing.T) {
	st := &authFakeState{}
	fake := newAuthFake(t, st)
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: nacos\n", 0o600)

	// --password warns on stderr and works.
	res := runCLI(t, []string{"--username", "admin", "--password", "pw", "namespace", "list"}, runOpts{home: home, env: map[string]string{"XDG_CACHE_HOME": t.TempDir()}})
	if res.code != 0 {
		t.Fatalf("--password: code=%d stderr=%q", res.code, res.stderr)
	}
	if !strings.Contains(res.stderr, "warning:") || !strings.Contains(res.stderr, "--password") {
		t.Errorf("expected --password warning, stderr=%q", res.stderr)
	}
	if strings.Contains(res.stderr, "pw") && !strings.Contains(res.stderr, "--password") {
		t.Errorf("password leaked: %q", res.stderr)
	}

	// --password-stdin reads the first line without warning.
	res = runCLI(t, []string{"--username", "admin", "--password-stdin", "namespace", "list"}, runOpts{home: home, stdin: "pw\n", env: map[string]string{"XDG_CACHE_HOME": t.TempDir()}})
	if res.code != 0 || strings.Contains(res.stderr, "warning:") {
		t.Errorf("--password-stdin: code=%d stderr=%q", res.code, res.stderr)
	}

	// --token-stdin sets the static token.
	home2 := t.TempDir()
	writeProfile(t, home2, "default", "server: "+serverURL(fake)+"\nauth:\n  type: token\n", 0o600)
	res = runCLI(t, []string{"--token-stdin", "namespace", "list"}, runOpts{home: home2, stdin: "stdin-token\n"})
	if res.code != 0 || st.seenHeader[len(st.seenHeader)-1] != "stdin-token" {
		t.Errorf("--token-stdin: code=%d headers=%v stderr=%q", res.code, st.seenHeader, res.stderr)
	}

	// conflicting flags
	res = runCLI(t, []string{"--password", "a", "--password-stdin", "namespace", "list"}, runOpts{home: home, stdin: "b\n"})
	if res.code != 2 || !strings.Contains(res.stderr, "cannot combine --password with --password-stdin") {
		t.Errorf("conflict: code=%d stderr=%q", res.code, res.stderr)
	}
	// empty stdin
	res = runCLI(t, []string{"--password-stdin", "namespace", "list"}, runOpts{home: home, stdin: "\n"})
	if res.code != 2 || !strings.Contains(res.stderr, "no value on stdin") {
		t.Errorf("empty stdin: code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestAliyunAuth(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		okData(w, `{}`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: aliyun\n  accessKey: ak\n  secretKey: sk\n  securityToken: sts\n", 0o600)

	res := runCLI(t, []string{"-n", "dev", "config", "get", "my-data", "--group", "G"}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("config get: code=%d stderr=%q", res.code, res.stderr)
	}
	req := fake.last()
	if req.Header.Get("Spas-AccessKey") != "ak" || req.Header.Get("Spas-SecurityToken") != "sts" {
		t.Errorf("headers = %v", req.Header)
	}
	ts := req.Header.Get("timeStamp")
	if len(ts) != 13 {
		t.Errorf("timeStamp = %q", ts)
	}
	wantSig := client.SignSpas("sk", client.SignData("dev", "G", ts))
	if got := req.Header.Get("Spas-Signature"); got != wantSig {
		t.Errorf("signature = %q, want %q (signData tenant=dev group=G)", got, wantSig)
	}

	// AI path signs namespace (public normalized) + DEFAULT_GROUP.
	res = runCLI(t, []string{"skill", "list"}, runOpts{home: home})
	if res.code != 0 {
		t.Fatalf("skill list: code=%d stderr=%q", res.code, res.stderr)
	}
	req = fake.last()
	ts = req.Header.Get("timeStamp")
	wantSig = client.SignSpas("sk", client.SignData("public", "DEFAULT_GROUP", ts))
	if got := req.Header.Get("Spas-Signature"); got != wantSig {
		t.Errorf("ai signature = %q, want %q", got, wantSig)
	}
	if wantSig != client.SignSpas("sk", "DEFAULT_GROUP+"+ts) {
		t.Errorf("ai signData should be DEFAULT_GROUP+ts")
	}
}

func TestOIDCAuth(t *testing.T) {
	var mu sync.Mutex
	tokenCalls := 0
	discoveryCalls := 0
	var idp *fakeNacos
	idp = newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			discoveryCalls++
			writeJSON(w, 200, fmt.Sprintf(`{"token_endpoint":"%s/oauth/token"}`, idpURL(idp)))
		case "/oauth/token":
			tokenCalls++
			_ = r.ParseForm()
			if r.FormValue("grant_type") != "client_credentials" || r.FormValue("client_id") != "cid" || r.FormValue("client_secret") != "csec" || r.FormValue("scope") != "openid" {
				writeJSON(w, 401, `{"error":"invalid_client","error_description":"bad client"}`)
				return
			}
			writeJSON(w, 200, fmt.Sprintf(`{"access_token":"oidc-%d","expires_in":3600}`, tokenCalls))
		default:
			writeJSON(w, 404, `{}`)
		}
	})
	var fake *fakeNacos
	apiCalls := 0
	fake = newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path != "/nacos/v3/admin/core/namespace/list" {
			writeJSON(w, 404, `{"code":404,"message":"not found"}`)
			return
		}
		apiCalls++
		if r.Header.Get("accessToken") == "" {
			writeJSON(w, 403, `{"code":10001,"message":"no token"}`)
			return
		}
		okData(w, `[]`)
	})
	home := t.TempDir()
	cache := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: oidc\n  issuer: "+idpURL(idp)+"\n  clientId: cid\n  clientSecret: csec\n", 0o600)
	opts := runOpts{home: home, env: map[string]string{"XDG_CACHE_HOME": cache}}

	res := runCLI(t, []string{"namespace", "list"}, opts)
	if res.code != 0 {
		t.Fatalf("exit=%d stderr=%s", res.code, res.stderr)
	}
	if tokenCalls != 1 || discoveryCalls != 1 || fake.last().Header.Get("accessToken") != "oidc-1" {
		t.Errorf("tokenCalls=%d discovery=%d header=%q", tokenCalls, discoveryCalls, fake.last().Header.Get("accessToken"))
	}
	// cached on second run
	res = runCLI(t, []string{"namespace", "list"}, opts)
	if res.code != 0 || tokenCalls != 1 {
		t.Errorf("cached run: code=%d tokenCalls=%d stderr=%s", res.code, tokenCalls, res.stderr)
	}
	_ = apiCalls

	// Refresh before expiry: now + 20s with expires_in=10 (refreshAt ~ +9s).
	base := time.Unix(1700000000, 0)
	tokenCalls = 0
	home2 := t.TempDir()
	cache2 := t.TempDir()
	var idp2 *fakeNacos
	idp2 = newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			writeJSON(w, 200, fmt.Sprintf(`{"token_endpoint":"%s/oauth/token"}`, idpURL(idp2)))
		case "/oauth/token":
			tokenCalls++
			writeJSON(w, 200, fmt.Sprintf(`{"access_token":"oidc-%d","expires_in":10}`, tokenCalls))
		}
	})
	fake2 := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.URL.Path == "/nacos/v3/auth/user/login" {
			writeJSON(w, 403, `{"code":23000,"message":"login unsupported"}`)
			return
		}
		okData(w, `[]`)
	})
	writeProfile(t, home2, "default", "server: "+serverURL(fake2)+"\nauth:\n  type: oidc\n  issuer: "+idpURL(idp2)+"\n  clientId: cid\n  clientSecret: csec\n", 0o600)
	now := base
	opts2 := runOpts{home: home2, env: map[string]string{"XDG_CACHE_HOME": cache2}, app: func(a *App) { a.Now = func() time.Time { return now } }}
	_ = runCLI(t, []string{"namespace", "list"}, opts2)
	now = base.Add(20 * time.Second)
	_ = runCLI(t, []string{"namespace", "list"}, opts2)
	if tokenCalls != 2 {
		t.Errorf("expected refresh after expiry window, tokenCalls=%d", tokenCalls)
	}

	// Bad client credentials -> auth error with IdP description.
	var badIDP *fakeNacos
	badIDP = newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			writeJSON(w, 200, fmt.Sprintf(`{"token_endpoint":"%s/oauth/token"}`, idpURL(badIDP)))
		case "/oauth/token":
			writeJSON(w, 401, `{"error":"invalid_client","error_description":"bad client"}`)
		}
	})
	home3 := t.TempDir()
	writeProfile(t, home3, "default", "server: "+serverURL(fake)+"\nauth:\n  type: oidc\n  issuer: "+idpURL(badIDP)+"\n  clientId: cid\n  clientSecret: wrong\n", 0o600)
	res = runCLI(t, []string{"namespace", "list"}, runOpts{home: home3, env: map[string]string{"XDG_CACHE_HOME": t.TempDir()}})
	if res.code != 3 || !strings.Contains(res.stderr, "bad client") || !strings.Contains(res.stderr, "error: auth: oidc token request failed") {
		t.Errorf("bad client: code=%d stderr=%q", res.code, res.stderr)
	}
}

func idpURL(f *fakeNacos) string { return f.server.URL }

func TestOIDC403RefreshRetry(t *testing.T) {
	var mu sync.Mutex
	tokenCalls := 0
	var idp *fakeNacos
	idp = newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			writeJSON(w, 200, fmt.Sprintf(`{"token_endpoint":"%s/oauth/token"}`, idpURL(idp)))
		case "/oauth/token":
			tokenCalls++
			writeJSON(w, 200, fmt.Sprintf(`{"access_token":"oidc-%d","expires_in":3600}`, tokenCalls))
		}
	})
	apiCalls := 0
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path == "/nacos/v3/admin/core/namespace/list" {
			apiCalls++
			if r.Header.Get("accessToken") == "oidc-1" {
				writeJSON(w, 403, `{"code":10001,"message":"expired"}`)
				return
			}
			okData(w, `[]`)
		}
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: oidc\n  issuer: "+idpURL(idp)+"\n  clientId: cid\n  clientSecret: csec\n", 0o600)
	res := runCLI(t, []string{"namespace", "list"}, runOpts{home: home, env: map[string]string{"XDG_CACHE_HOME": t.TempDir()}})
	if res.code != 0 {
		t.Fatalf("exit=%d stderr=%s", res.code, res.stderr)
	}
	if tokenCalls != 2 || apiCalls != 2 {
		t.Errorf("tokenCalls=%d apiCalls=%d", tokenCalls, apiCalls)
	}
}

func TestOIDCDirectTokenEndpoint(t *testing.T) {
	tokenCalls := 0
	idp := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.URL.Path == "/oauth/token" {
			tokenCalls++
			_ = r.ParseForm()
			if r.FormValue("grant_type") != "client_credentials" || r.FormValue("scope") != "custom-scope" {
				writeJSON(w, 400, `{"error":"invalid_request"}`)
				return
			}
			writeJSON(w, 200, `{"access_token":"direct-token","expires_in":600}`)
			return
		}
		writeJSON(w, 404, `{}`)
	})
	var seen string
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.URL.Path == "/nacos/v3/admin/core/namespace/list" {
			seen = r.Header.Get("accessToken")
			okData(w, `[]`)
			return
		}
		writeJSON(w, 404, `{}`)
	})
	home := t.TempDir()
	writeProfile(t, home, "default", "server: "+serverURL(fake)+"\nauth:\n  type: oidc\n  tokenEndpoint: "+idpURL(idp)+"/oauth/token\n  clientId: cid\n  clientSecret: csec\n  scope: custom-scope\n", 0o600)
	res := runCLI(t, []string{"namespace", "list"}, runOpts{home: home, env: map[string]string{"XDG_CACHE_HOME": t.TempDir()}})
	if res.code != 0 || seen != "direct-token" || tokenCalls != 1 {
		t.Fatalf("code=%d seen=%q tokenCalls=%d stderr=%q", res.code, seen, tokenCalls, res.stderr)
	}
}
