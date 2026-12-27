package client

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/devcxl/nacos-admin-cli/internal/config"
)

func TestValidateTokenEndpoint(t *testing.T) {
	cases := []struct {
		endpoint string
		issuer   string
		ok       bool
	}{
		{"https://idp.example/token", "https://idp.example", true},
		{"http://idp.example/token", "https://idp.example", false},
		{"http://127.0.0.1:8080/token", "https://idp.example", true},
		{"https://idp.example/token", "http://idp.example", true},
		{"ftp://idp.example/token", "https://idp.example", false},
		{"/relative/token", "https://idp.example", false},
	}
	for _, tc := range cases {
		err := validateTokenEndpoint(tc.endpoint, tc.issuer)
		if (err == nil) != tc.ok {
			t.Errorf("validateTokenEndpoint(%q, %q) err=%v, want ok=%v", tc.endpoint, tc.issuer, err, tc.ok)
		}
	}
}

func TestWriteOutputAtomic0600(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.bin")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeOutput(path, []byte("new")); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %o, want 600", info.Mode().Perm())
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "new" {
		t.Errorf("content = %q", raw)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("leftover temp files: %v", entries)
	}
}

func TestTokenCacheRewriteTightensPermissions(t *testing.T) {
	dir := t.TempDir()
	c := New(Options{
		Server:      "http://127.0.0.1:1",
		Auth:        config.Auth{Type: "nacos", Username: "u", Password: "p"},
		CacheDir:    dir,
		Now:         func() time.Time { return time.Unix(1000, 0) },
		Timeout:     time.Second,
		ProfileName: "default",
	})
	path := c.cachePath()
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	c.saveCachedToken("tok", 2000)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("cache mode = %o, want 600", info.Mode().Perm())
	}
}
