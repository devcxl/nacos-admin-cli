package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileAddNacos(t *testing.T) {
	home := t.TempDir()
	res := runCLI(t, []string{
		"profile", "add", "dev",
		"--server", "127.0.0.1:8848",
		"--username", "u",
		"--password-stdin",
		"--use",
		"--format", "json",
	}, runOpts{home: home, stdin: "secret\n"})
	if res.code != 0 {
		t.Fatalf("profile add: code=%d stderr=%q", res.code, res.stderr)
	}
	m := mustJSON(t, res.stdout)
	if m["name"] != "dev" || m["current"] != true || m["server"] != "http://127.0.0.1:8848/nacos" {
		t.Errorf("profile add output = %v", m)
	}
	path := filepath.Join(home, ".nacos-admin", "dev.yaml")
	if m["path"] != path {
		t.Errorf("path = %v, want %s", m["path"], path)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("profile mode = %o, want 600", info.Mode().Perm())
	}
	raw, _ := os.ReadFile(path)
	for _, want := range []string{
		"server: http://127.0.0.1:8848/nacos",
		"namespace: public",
		"timeout: 30s",
		"type: nacos",
		"username: u",
		"password: secret",
	} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("profile yaml missing %q:\n%s", want, raw)
		}
	}
	if got := runCLI(t, []string{"profile", "show", "dev", "--format", "json"}, runOpts{home: home}); got.code != 0 || !strings.Contains(got.stdout, `"password":"***"`) || strings.Contains(got.stdout, "secret") {
		t.Errorf("profile show after add: code=%d stdout=%s stderr=%s", got.code, got.stdout, got.stderr)
	}
	// Without --force an existing profile is not overwritten.
	res = runCLI(t, []string{"profile", "add", "dev", "--server", "http://other:8848", "--auth-type", "none"}, runOpts{home: home})
	if res.code != 2 || !strings.Contains(res.stderr, "profile already exists: dev") || !strings.Contains(res.stderr, "--force") {
		t.Errorf("overwrite guard: code=%d stderr=%q", res.code, res.stderr)
	}
	// --force overwrites the file; dev stays current.
	res = runCLI(t, []string{"profile", "add", "dev", "--server", "http://other:8848", "--auth-type", "none", "--force"}, runOpts{home: home})
	if res.code != 0 {
		t.Errorf("force overwrite: code=%d stderr=%q", res.code, res.stderr)
	}
	// Adding a non-active profile without --use prints a warning.
	res = runCLI(t, []string{"profile", "add", "other", "--server", "http://other:8848", "--auth-type", "none"}, runOpts{home: home})
	if res.code != 0 || !strings.Contains(res.stderr, "not active") {
		t.Errorf("inactive warning: code=%d stderr=%q", res.code, res.stderr)
	}
	raw, _ = os.ReadFile(path)
	if strings.Contains(string(raw), "secret") || !strings.Contains(string(raw), "server: http://other:8848/nacos") {
		t.Errorf("overwritten profile = %s", raw)
	}
}

func TestProfileAddAuthTypes(t *testing.T) {
	home := t.TempDir()
	cases := []struct {
		name  string
		stdin string
		args  []string
		wants []string
	}{
		{
			name:  "token",
			stdin: "tok-value\n",
			args:  []string{"profile", "add", "prod", "--server", "http://x:8848", "--token-stdin"},
			wants: []string{"type: token", "token: tok-value"},
		},
		{
			name:  "aliyun",
			stdin: "sk-value\nst-value\n",
			args:  []string{"profile", "add", "ali", "--server", "http://x:8848", "--auth-type", "aliyun", "--access-key", "ak-value", "--secret-key-stdin", "--security-token-stdin"},
			wants: []string{"type: aliyun", "accessKey: ak-value", "secretKey: sk-value", "securityToken: st-value"},
		},
		{
			name:  "oidc",
			stdin: "cs-value\n",
			args:  []string{"profile", "add", "oidc", "--server", "http://x:8848", "--issuer", "https://idp.example.com", "--client-id", "cid", "--client-secret-stdin"},
			wants: []string{"type: oidc", "issuer: https://idp.example.com", "clientId: cid", "clientSecret: cs-value", "scope: openid"},
		},
		{
			name:  "none",
			args:  []string{"profile", "add", "anon", "--server", "http://x:8848", "--auth-type", "none"},
			wants: []string{"type: none"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := runCLI(t, tc.args, runOpts{home: home, stdin: tc.stdin})
			if res.code != 0 {
				t.Fatalf("add: code=%d stderr=%q", res.code, res.stderr)
			}
			name := tc.args[2]
			raw, err := os.ReadFile(filepath.Join(home, ".nacos-admin", name+".yaml"))
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tc.wants {
				if !strings.Contains(string(raw), want) {
					t.Errorf("yaml missing %q:\n%s", want, raw)
				}
			}
		})
	}
}

func TestProfileAddValidation(t *testing.T) {
	home := t.TempDir()
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"missing name", []string{"profile", "add"}, "requires exactly one profile name"},
		{"bad name", []string{"profile", "add", "../evil", "--server", "http://x:8848"}, "invalid profile name"},
		{"missing server", []string{"profile", "add", "dev"}, "server is required"},
		{"nacos missing password", []string{"profile", "add", "dev", "--server", "http://x:8848", "--username", "u"}, "requires username and password"},
		{"token missing", []string{"profile", "add", "dev", "--server", "http://x:8848", "--auth-type", "token"}, "requires a token"},
		{"aliyun missing key", []string{"profile", "add", "dev", "--server", "http://x:8848", "--auth-type", "aliyun"}, "requires accessKey and secretKey"},
		{"oidc missing issuer", []string{"profile", "add", "dev", "--server", "http://x:8848", "--auth-type", "oidc", "--client-id", "c"}, "requires --issuer or --token-endpoint"},
		{"unknown auth", []string{"profile", "add", "dev", "--server", "http://x:8848", "--auth-type", "bogus"}, "unknown auth type"},
		{"invalid timeout", []string{"profile", "add", "dev", "--server", "http://x:8848", "--timeout", "nope"}, "invalid timeout"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := runCLI(t, tc.args, runOpts{home: home})
			if res.code != 2 || !strings.Contains(res.stderr, tc.want) {
				t.Errorf("code=%d stderr=%q, want %q", res.code, res.stderr, tc.want)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(home, "evil.yaml")); err == nil {
		t.Errorf("invalid profile name escaped the profile directory")
	}
	// An invalid name passed via --profile is also rejected.
	res := runCLI(t, []string{"--profile", "../evil", "namespace", "list", "--dry-run"}, runOpts{home: home})
	if res.code != 2 || !strings.Contains(res.stderr, "invalid profile name") {
		t.Errorf("--profile invalid name: code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestNoServerHintMentionsProfileAdd(t *testing.T) {
	res := runCLI(t, []string{"status"}, runOpts{home: t.TempDir()})
	if res.code != 2 || !strings.Contains(res.stderr, "profile add") {
		t.Errorf("no server hint: code=%d stderr=%q", res.code, res.stderr)
	}
}
