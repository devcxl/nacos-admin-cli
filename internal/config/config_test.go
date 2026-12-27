package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNormalizeServer(t *testing.T) {
	cases := []struct{ in, want string }{
		{"127.0.0.1:8848", "http://127.0.0.1:8848/nacos"},
		{"http://127.0.0.1:8848", "http://127.0.0.1:8848/nacos"},
		{"http://127.0.0.1:8848/", "http://127.0.0.1:8848/nacos"},
		{"https://nacos.example.com:8848/nacos/", "https://nacos.example.com:8848/nacos"},
		{"https://nacos.example.com/custom", "https://nacos.example.com/custom"},
	}
	for _, c := range cases {
		got, err := NormalizeServer(c.in)
		if err != nil || got != c.want {
			t.Errorf("NormalizeServer(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	for _, bad := range []string{"", "ftp://x", "http://"} {
		if _, err := NormalizeServer(bad); err == nil {
			t.Errorf("NormalizeServer(%q) should fail", bad)
		}
	}
}

func TestInferAuthType(t *testing.T) {
	cases := []struct {
		a    Auth
		want string
	}{
		{Auth{}, "none"},
		{Auth{Username: "u"}, "nacos"},
		{Auth{Password: "p"}, "nacos"},
		{Auth{AccessKey: "ak", SecretKey: "sk"}, "aliyun"},
		{Auth{Token: "t"}, "token"},
		{Auth{Issuer: "https://idp"}, "oidc"},
		{Auth{ClientID: "c"}, "oidc"},
		{Auth{TokenEndpoint: "https://idp/token"}, "oidc"},
	}
	for _, c := range cases {
		if got := InferAuthType(c.a); got != c.want {
			t.Errorf("InferAuthType(%+v) = %q, want %q", c.a, got, c.want)
		}
	}
}

func TestResolvePriority(t *testing.T) {
	prof := &Profile{
		Server:    "profile-host",
		Namespace: "prof-ns",
		Timeout:   "10s",
		Auth:      Auth{Username: "pu", Password: "pp"},
	}
	env := Overrides{Server: "env-host", Namespace: "env-ns"}
	flags := Overrides{Server: "flag-host"}

	res, err := Resolve(prof, "default", env, flags)
	if err != nil {
		t.Fatal(err)
	}
	if res.Server != "http://flag-host/nacos" {
		t.Errorf("server = %q", res.Server)
	}
	if res.Namespace != "env-ns" {
		t.Errorf("namespace = %q", res.Namespace)
	}
	if res.Timeout != 10*time.Second {
		t.Errorf("timeout = %v", res.Timeout)
	}
	if res.Auth.Type != "nacos" || res.Auth.Username != "pu" || res.Auth.Password != "pp" {
		t.Errorf("auth = %+v", res.Auth)
	}

	res, err = Resolve(prof, "default", Overrides{}, Overrides{Namespace: "flag-ns", Timeout: "5s"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Namespace != "flag-ns" || res.Timeout != 5*time.Second || res.Server != "http://profile-host/nacos" {
		t.Errorf("res = %+v", res)
	}

	if _, err := Resolve(&Profile{}, "default", Overrides{}, Overrides{}); err == nil || !IsUsage(err) {
		t.Errorf("missing server should be usage error, got %v", err)
	}
	if _, err := Resolve(prof, "default", Overrides{}, Overrides{AuthType: "bogus"}); err == nil {
		t.Errorf("unknown auth type should fail")
	}
	if _, err := Resolve(prof, "default", Overrides{}, Overrides{Timeout: "nope"}); err == nil {
		t.Errorf("bad timeout should fail")
	}
}

func TestResolveDefaults(t *testing.T) {
	res, err := Resolve(&Profile{Server: "127.0.0.1:8848"}, "default", Overrides{}, Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Namespace != "public" || res.Timeout != 30*time.Second || res.Auth.Type != "none" {
		t.Errorf("defaults = %+v", res)
	}
}

func TestEnvOverrides(t *testing.T) {
	env := map[string]string{
		"NACOS_ADMIN_SERVER":              "srv",
		"NACOS_ADMIN_NAMESPACE":           "ns",
		"NACOS_ADMIN_TIMEOUT":             "1m",
		"NACOS_ADMIN_AUTH_TYPE":           "token",
		"NACOS_ADMIN_USERNAME":            "u",
		"NACOS_ADMIN_PASSWORD":            "p",
		"NACOS_ADMIN_ACCESS_KEY":          "ak",
		"NACOS_ADMIN_SECRET_KEY":          "sk",
		"NACOS_ADMIN_SECURITY_TOKEN":      "st",
		"NACOS_ADMIN_TOKEN":               "tok",
		"NACOS_ADMIN_OIDC_ISSUER":         "iss",
		"NACOS_ADMIN_OIDC_TOKEN_ENDPOINT": "te",
		"NACOS_ADMIN_OIDC_CLIENT_ID":      "cid",
		"NACOS_ADMIN_OIDC_CLIENT_SECRET":  "csec",
		"NACOS_ADMIN_OIDC_SCOPE":          "sc",
	}
	o := EnvOverrides(func(k string) string { return env[k] })
	if o.Server != "srv" || o.Namespace != "ns" || o.Timeout != "1m" || o.AuthType != "token" || o.Username != "u" ||
		o.Password != "p" || o.AccessKey != "ak" || o.SecretKey != "sk" || o.SecurityToken != "st" || o.Token != "tok" ||
		o.Issuer != "iss" || o.TokenEndpoint != "te" || o.ClientID != "cid" || o.ClientSecret != "csec" || o.Scope != "sc" {
		t.Errorf("env overrides = %+v", o)
	}
}

func TestProfileFiles(t *testing.T) {
	dir := t.TempDir()
	p, path, err := LoadProfile(dir, "default")
	if err != nil || p != nil {
		t.Fatalf("missing profile: %v %v", p, err)
	}
	if path != filepath.Join(dir, "default.yaml") {
		t.Errorf("path = %q", path)
	}
	raw := "server: http://127.0.0.1:8848\nnamespace: dev\nauth:\n  username: u\n  password: secret\n"
	full := filepath.Join(dir, "dev.yaml")
	if err := os.WriteFile(full, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	p, _, err = LoadProfile(dir, "dev")
	if err != nil || p.Server != "http://127.0.0.1:8848" || p.Namespace != "dev" || p.Auth.Password != "secret" {
		t.Fatalf("load profile: %+v %v", p, err)
	}
	names, err := ListProfiles(dir)
	if err != nil || len(names) != 1 || names[0] != "dev" {
		t.Errorf("list = %v %v", names, err)
	}
	if ReadCurrent(dir) != "default" {
		t.Errorf("current default = %q", ReadCurrent(dir))
	}
	if err := WriteCurrent(dir, "dev"); err != nil {
		t.Fatal(err)
	}
	if ReadCurrent(dir) != "dev" {
		t.Errorf("current = %q", ReadCurrent(dir))
	}
	info, _ := os.Stat(filepath.Join(dir, "current"))
	if info.Mode().Perm()&0o077 != 0 {
		t.Errorf("current file mode = %o", info.Mode().Perm())
	}
	san := Sanitize(*p)
	if san.Auth.Password != "***" || san.Auth.Username != "u" || san.Server != p.Server {
		t.Errorf("sanitized = %+v", san.Auth)
	}
	if w := FileWarning(full); w == "" {
		if err := os.Chmod(full, 0o644); err != nil {
			t.Fatal(err)
		}
		if FileWarning(full) == "" {
			t.Errorf("expected warning for 0644 profile")
		}
	}
	if FileWarning(full) == "" {
		t.Errorf("expected warning for 0644 profile")
	}
	if err := os.Chmod(full, 0o600); err != nil {
		t.Fatal(err)
	}
	if FileWarning(full) != "" {
		t.Errorf("unexpected warning for 0600 profile")
	}
}

func TestProfileNameAndWrite(t *testing.T) {
	for _, bad := range []string{"", ".hidden", "..", "../x", "a/b", "a b", "名字"} {
		if err := ValidateProfileName(bad); err == nil {
			t.Errorf("ValidateProfileName(%q) should fail", bad)
		}
	}
	for _, ok := range []string{"default", "dev", "prod-1", "my.profile", "a_b"} {
		if err := ValidateProfileName(ok); err != nil {
			t.Errorf("ValidateProfileName(%q) = %v", ok, err)
		}
	}
	dir := filepath.Join(t.TempDir(), ".nacos-admin")
	path, err := WriteProfile(dir, "dev", &Profile{
		Server:    "http://127.0.0.1:8848/nacos",
		Namespace: "public",
		Timeout:   "30s",
		Auth:      Auth{Type: "token", Token: "tok"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, "dev.yaml") {
		t.Errorf("path = %q", path)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %o, want 600", info.Mode().Perm())
	}
	p, _, err := LoadProfile(dir, "dev")
	if err != nil || p == nil || p.Auth.Type != "token" || p.Auth.Token != "tok" {
		t.Fatalf("load written profile: %+v %v", p, err)
	}
	if _, err := WriteProfile(dir, "../evil", p); err == nil {
		t.Errorf("WriteProfile accepted an unsafe name")
	}
}
