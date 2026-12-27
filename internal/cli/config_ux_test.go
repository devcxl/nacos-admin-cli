package cli

import (
	"strings"
	"testing"
)

func TestConfigDefaultGroupAndContentSources(t *testing.T) {
	dir := t.TempDir()
	file := writeFile(t, dir, "body.txt", "server.port=8080\n", 0o644)

	res := runCLI(t, []string{"--server", "http://x:8848", "config", "get", "my-data", "--dry-run", "--format", "json"}, runOpts{home: t.TempDir(), dir: dir})
	if res.code != 0 {
		t.Fatalf("config get dry-run: code=%d stderr=%q", res.code, res.stderr)
	}
	q := mustJSON(t, res.stdout)["query"].(map[string]any)
	if q["groupName"] != "DEFAULT_GROUP" {
		t.Errorf("default group not sent: %v", q)
	}
	// -g overrides the default.
	res = runCLI(t, []string{"--server", "http://x:8848", "config", "get", "my-data", "-g", "G", "--dry-run", "--format", "json"}, runOpts{home: t.TempDir(), dir: dir})
	if res.code != 0 {
		t.Fatalf("config get -g: code=%d stderr=%q", res.code, res.stderr)
	}
	if q := mustJSON(t, res.stdout)["query"].(map[string]any); q["groupName"] != "G" {
		t.Errorf("-g override: %v", q)
	}
	// Search filter must not default to DEFAULT_GROUP.
	res = runCLI(t, []string{"--server", "http://x:8848", "config", "search", "--config-detail", "x", "--dry-run", "--format", "json"}, runOpts{home: t.TempDir(), dir: dir})
	if res.code != 0 {
		t.Fatalf("config search dry-run: code=%d stderr=%q", res.code, res.stderr)
	}
	if q := mustJSON(t, res.stdout)["query"].(map[string]any); q["groupName"] != nil {
		t.Errorf("search group filter should stay unset: %v", q)
	}
	// --content @file
	res = runCLI(t, []string{"--server", "http://x:8848", "config", "publish", "my-data", "--content", "@" + file, "--dry-run", "--format", "json"}, runOpts{home: t.TempDir(), dir: dir})
	if res.code != 0 {
		t.Fatalf("publish @file: code=%d stderr=%q", res.code, res.stderr)
	}
	body := mustJSON(t, res.stdout)["body"].(map[string]any)
	if body["content"] != "server.port=8080\n" || body["groupName"] != "DEFAULT_GROUP" {
		t.Errorf("publish @file body = %v", body)
	}
	// --content - reads stdin
	res = runCLI(t, []string{"--server", "http://x:8848", "config", "publish", "my-data", "--content", "-", "--dry-run", "--format", "json"}, runOpts{home: t.TempDir(), dir: dir, stdin: "a=1\nb=2\n"})
	if res.code != 0 {
		t.Fatalf("publish stdin: code=%d stderr=%q", res.code, res.stderr)
	}
	if body := mustJSON(t, res.stdout)["body"].(map[string]any); body["content"] != "a=1\nb=2\n" {
		t.Errorf("publish stdin body = %v", body)
	}
	// @@ escapes a literal leading @
	res = runCLI(t, []string{"--server", "http://x:8848", "config", "publish", "my-data", "--content", "@@literal", "--dry-run", "--format", "json"}, runOpts{home: t.TempDir(), dir: dir})
	if res.code != 0 {
		t.Fatalf("publish @@: code=%d stderr=%q", res.code, res.stderr)
	}
	if body := mustJSON(t, res.stdout)["body"].(map[string]any); body["content"] != "@literal" {
		t.Errorf("publish @@ body = %v", body)
	}
	// Missing @file is a usage error.
	res = runCLI(t, []string{"--server", "http://x:8848", "config", "publish", "my-data", "--content", "@nope.txt", "--dry-run"}, runOpts{home: t.TempDir(), dir: dir})
	if res.code != 2 || !strings.Contains(res.stderr, "cannot read --content from file") {
		t.Errorf("publish missing file: code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestPromptTemplateFromFile(t *testing.T) {
	dir := t.TempDir()
	tpl := writeFile(t, dir, "tpl.txt", "Hello {{name}}\n", 0o644)
	res := runCLI(t, []string{"--server", "http://x:8848", "prompt", "draft", "update", "my-prompt", "--template", "@" + tpl, "--dry-run", "--format", "json"}, runOpts{home: t.TempDir(), dir: dir})
	if res.code != 0 {
		t.Fatalf("prompt draft update: code=%d stderr=%q", res.code, res.stderr)
	}
	body := mustJSON(t, res.stdout)["body"].(map[string]any)
	if body["template"] != "Hello {{name}}\n" {
		t.Errorf("template body = %v", body)
	}
}
