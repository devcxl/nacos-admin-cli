//go:build integration

// Package integration exercises the compiled nacos-admin binary against real
// Nacos 3.3 servers started by docker compose (Admin API auth on and off).
package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

type result struct {
	stdout string
	stderr string
	code   int
}

func run(t *testing.T, bin, home string, args ...string) result {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(),
		"HOME="+home,
		"XDG_CACHE_HOME="+filepath.Join(home, "cache"),
		"NACOS_ADMIN_SERVER=",
		"NACOS_ADMIN_CONFIG=",
		"NACOS_ADMIN_PROFILE=",
	)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run %v: %v", args, err)
		}
	}
	return result{stdout: out.String(), stderr: errBuf.String(), code: code}
}

func mustOK(t *testing.T, r result, what string) result {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("%s: exit=%d\nstdout: %s\nstderr: %s", what, r.code, r.stdout, r.stderr)
	}
	return r
}

func writeProfile(t *testing.T, home, server, username, password string) string {
	t.Helper()
	dir := filepath.Join(home, ".nacos-admin")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "it.yaml")
	content := fmt.Sprintf("server: %s\nnamespace: public\nauth:\n  type: nacos\n  username: %s\n  password: %s\n", server, username, password)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// initAdmin bootstraps the default admin password on a fresh Nacos 3.x
// instance. If an administrator already exists the call is ignored.
func initAdmin(t *testing.T, server, password string) {
	t.Helper()
	form := url.Values{}
	form.Set("password", password)
	resp, err := http.PostForm(server+"/v3/auth/user/admin", form)
	if err != nil {
		t.Logf("admin bootstrap request failed (may already be initialized): %v", err)
		return
	}
	defer resp.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	t.Logf("admin bootstrap: HTTP %d %v", resp.StatusCode, body)
}

func TestIntegration(t *testing.T) {
	bin := envOr("NACOS_ADMIN_IT_BIN", "")
	if bin == "" {
		t.Fatal("NACOS_ADMIN_IT_BIN must point at the compiled nacos-admin binary")
	}
	if _, err := os.Stat(bin); err != nil {
		t.Fatalf("binary %s: %v", bin, err)
	}
	authURL := envOr("NACOS_ADMIN_IT_URL", "http://127.0.0.1:18848/nacos")
	noauthURL := envOr("NACOS_ADMIN_IT_NOAUTH_URL", "http://127.0.0.1:18849/nacos")
	username := envOr("NACOS_ADMIN_IT_USERNAME", "nacos")
	password := envOr("NACOS_ADMIN_IT_PASSWORD", "nacos-admin-it-pass")
	home := t.TempDir()
	writeProfile(t, home, authURL, username, password)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	ns := "it-ns-" + suffix

	// Admin password bootstrap is only allowed while no global admin exists.
	initAdmin(t, authURL, password)

	t.Run("version", func(t *testing.T) {
		r := mustOK(t, run(t, bin, home, "version"), "version")
		if !strings.Contains(r.stdout, "nacos-admin") {
			t.Errorf("version output = %q", r.stdout)
		}
	})

	t.Run("status public endpoint", func(t *testing.T) {
		r := mustOK(t, run(t, bin, home, "--server", authURL, "status", "--format", "json"), "status")
		m := map[string]any{}
		if err := json.Unmarshal([]byte(r.stdout), &m); err != nil {
			t.Fatalf("status JSON: %v (%q)", err, r.stdout)
		}
		if m["version"] == nil {
			t.Errorf("status data missing version: %v", m)
		}
		t.Logf("server state: version=%v auth_enabled=%v startup_mode=%v", m["version"], m["auth_enabled"], m["startup_mode"])
		mustOK(t, run(t, bin, home, "--server", authURL, "status", "liveness"), "liveness")
		mustOK(t, run(t, bin, home, "--server", authURL, "status", "readiness"), "readiness")
	})

	t.Run("auth required without credentials", func(t *testing.T) {
		r := run(t, bin, home, "--server", authURL, "namespace", "list")
		if r.code != 3 {
			t.Fatalf("expected exit 3, got %d\nstdout=%s\nstderr=%s", r.code, r.stdout, r.stderr)
		}
		if !strings.Contains(r.stderr, "error: auth:") {
			t.Errorf("stderr = %q", r.stderr)
		}
		t.Logf("unauthenticated 403 semantics: %s", strings.TrimSpace(r.stderr))
	})

	t.Run("nacos login and profile", func(t *testing.T) {
		r := mustOK(t, run(t, bin, home, "--profile", "it", "namespace", "list", "--format", "json"), "namespace list")
		if !strings.HasPrefix(strings.TrimSpace(r.stdout), "[") {
			t.Errorf("namespace list = %q", r.stdout)
		}
		// second call should reuse the cached token without failing
		mustOK(t, run(t, bin, home, "--profile", "it", "namespace", "list"), "namespace list cached")
	})

	t.Run("wrong password", func(t *testing.T) {
		badHome := t.TempDir()
		writeProfile(t, badHome, authURL, username, "definitely-wrong-password")
		r := run(t, bin, badHome, "--profile", "it", "namespace", "list")
		if r.code != 3 || !strings.Contains(r.stderr, "error: auth:") {
			t.Fatalf("expected auth error exit 3, got code=%d stderr=%q", r.code, r.stderr)
		}
	})

	t.Run("auth disabled server", func(t *testing.T) {
		r := run(t, bin, home, "--server", noauthURL, "namespace", "list")
		if r.code != 0 {
			t.Fatalf("noauth namespace list: exit=%d stderr=%s", r.code, r.stderr)
		}
	})

	t.Run("api escape hatch", func(t *testing.T) {
		mustOK(t, run(t, bin, home, "--profile", "it", "api", "GET", "/v3/admin/core/state"), "api state")
		mustOK(t, run(t, bin, home, "--profile", "it", "api", "GET", "/nacos/v3/admin/core/state"), "api state with /nacos prefix")
		r := run(t, bin, home, "--profile", "it", "api", "GET", "/v3/auth/user/login")
		if r.code != 2 {
			t.Errorf("api out-of-scope should be usage error, got %d (%s)", r.code, r.stderr)
		}
	})

	t.Run("core namespace plugin node", func(t *testing.T) {
		mustOK(t, run(t, bin, home, "--profile", "it", "namespace", "create", "--id", ns, "--name", ns, "--desc", "integration"), "namespace create")
		r := mustOK(t, run(t, bin, home, "--profile", "it", "namespace", "exists", ns, "--format", "json"), "namespace exists")
		t.Logf("1.17 namespace exists raw data: %s", strings.TrimSpace(r.stdout))
		mustOK(t, run(t, bin, home, "--profile", "it", "namespace", "get", ns), "namespace get")
		mustOK(t, run(t, bin, home, "--profile", "it", "namespace", "list"), "namespace list")
		mustOK(t, run(t, bin, home, "--profile", "it", "namespace", "update", "--id", ns, "--name", ns+"-u"), "namespace update")
		mustOK(t, run(t, bin, home, "--profile", "it", "namespace", "delete", ns, "--dry-run"), "namespace delete dry-run")
		mustOK(t, run(t, bin, home, "--profile", "it", "namespace", "delete", ns), "namespace delete")
		mustOK(t, run(t, bin, home, "--profile", "it", "plugin", "list"), "plugin list")
		mustOK(t, run(t, bin, home, "--profile", "it", "node", "self"), "node self")
		mustOK(t, run(t, bin, home, "--profile", "it", "node", "list"), "node list")
	})

	t.Run("config publish query form upload download", func(t *testing.T) {
		dataID := "it-data-" + suffix
		mustOK(t, run(t, bin, home, "--profile", "it", "config", "publish", dataID, "--group", "DEFAULT_GROUP", "--content", "it.key=it.value", "--type", "properties"), "config publish")
		r := mustOK(t, run(t, bin, home, "--profile", "it", "config", "get", dataID, "--group", "DEFAULT_GROUP", "--format", "json"), "config get")
		if !strings.Contains(r.stdout, "it.key=it.value") {
			t.Errorf("config get content = %q", r.stdout)
		}
		mustOK(t, run(t, bin, home, "--profile", "it", "config", "list"), "config list")
		mustOK(t, run(t, bin, home, "--profile", "it", "config", "search", "--config-detail", "it.key", "--group", "DEFAULT_GROUP"), "config search")
		mustOK(t, run(t, bin, home, "--profile", "it", "config", "listeners", dataID, "--group", "DEFAULT_GROUP"), "config listeners")
		mustOK(t, run(t, bin, home, "--profile", "it", "config", "history", "list", dataID, "--group", "DEFAULT_GROUP"), "config history list")
		mustOK(t, run(t, bin, home, "--profile", "it", "config", "metadata", "set", dataID, "--group", "DEFAULT_GROUP", "--desc", "it"), "config metadata set")

		zipOut := filepath.Join(t.TempDir(), "configs.zip")
		mustOK(t, run(t, bin, home, "--profile", "it", "config", "export", "--data-id", dataID, "--group", "DEFAULT_GROUP", "-o", zipOut), "config export")
		info, err := os.Stat(zipOut)
		if err != nil || info.Size() == 0 {
			t.Fatalf("exported zip missing or empty: %v", err)
		}
		mustOK(t, run(t, bin, home, "--profile", "it", "config", "import", zipOut, "--policy", "OVERWRITE"), "config import")
		mustOK(t, run(t, bin, home, "--profile", "it", "config", "delete", dataID, "--group", "DEFAULT_GROUP"), "config delete")
		r = run(t, bin, home, "--profile", "it", "config", "get", dataID, "--group", "DEFAULT_GROUP")
		if r.code != 1 {
			t.Errorf("deleted config get should fail with exit 1, got %d stderr=%q", r.code, r.stderr)
		} else {
			t.Logf("deleted config error: %s", strings.TrimSpace(r.stderr))
		}
	})

	t.Run("naming service instance client", func(t *testing.T) {
		svc := "it-svc-" + suffix
		mustOK(t, run(t, bin, home, "--profile", "it", "service", "create", svc, "--group", "DEFAULT_GROUP", "--ephemeral"), "service create")
		mustOK(t, run(t, bin, home, "--profile", "it", "service", "get", svc, "--group", "DEFAULT_GROUP"), "service get")
		mustOK(t, run(t, bin, home, "--profile", "it", "service", "list"), "service list")
		mustOK(t, run(t, bin, home, "--profile", "it", "instance", "register", svc, "10.0.0.1", "8080", "--group", "DEFAULT_GROUP", "--ephemeral"), "instance register")
		// Ephemeral registration becomes visible asynchronously on some builds.
		deadline := time.Now().Add(5 * time.Second)
		for {
			r := run(t, bin, home, "--profile", "it", "instance", "get", svc, "10.0.0.1", "8080", "--group", "DEFAULT_GROUP")
			if r.code == 0 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("instance get did not see registered instance: exit=%d stderr=%s", r.code, r.stderr)
			}
			time.Sleep(250 * time.Millisecond)
		}
		r := mustOK(t, run(t, bin, home, "--profile", "it", "instance", "list", svc, "--group", "DEFAULT_GROUP", "--format", "json"), "instance list")
		if !strings.Contains(r.stdout, "10.0.0.1") {
			t.Errorf("instance list missing registered ip: %s", r.stdout)
		}
		mustOK(t, run(t, bin, home, "--profile", "it", "instance", "deregister", svc, "10.0.0.1", "8080", "--group", "DEFAULT_GROUP"), "instance deregister")
		mustOK(t, run(t, bin, home, "--profile", "it", "client", "list"), "client list")
		mustOK(t, run(t, bin, home, "--profile", "it", "service", "delete", svc, "--group", "DEFAULT_GROUP"), "service delete")
	})

	t.Run("pipeline duplicate paths and loader shapes", func(t *testing.T) {
		// Compare the current (/list, /detail) and legacy (deprecated) pipeline paths.
		for _, p := range []string{
			"/v3/admin/ai/pipelines/list?resourceType=skill",
			"/v3/admin/ai/pipelines?resourceType=skill",
		} {
			r := run(t, bin, home, "--profile", "it", "api", "GET", p, "--format", "json")
			t.Logf("pipeline path %s -> exit=%d stdout=%s stderr=%s", p, r.code, strings.TrimSpace(r.stdout), strings.TrimSpace(r.stderr))
		}
		r := mustOK(t, run(t, bin, home, "--profile", "it", "pipeline", "list", "--resource-type", "skill", "--format", "json"), "pipeline list")
		t.Logf("pipeline list output: %s", strings.TrimSpace(r.stdout))
		for _, p := range []string{
			"/v3/admin/ai/pipelines/detail?pipelineId=does-not-exist",
			"/v3/admin/ai/pipelines/does-not-exist",
		} {
			r := run(t, bin, home, "--profile", "it", "api", "GET", p, "--format", "json")
			t.Logf("pipeline detail path %s -> exit=%d stdout=%s stderr=%s", p, r.code, strings.TrimSpace(r.stdout), strings.TrimSpace(r.stderr))
		}
		// Best-effort observation of legacy loader endpoints (1.2/1.3).
		r = run(t, bin, home, "--profile", "it", "api", "POST", "/v3/admin/core/loader/reloadCurrent", "-p", "count=1")
		t.Logf("1.2 loader/reloadCurrent -> exit=%d stdout=%s stderr=%s", r.code, strings.TrimSpace(r.stdout), strings.TrimSpace(r.stderr))
		conn := run(t, bin, home, "--profile", "it", "api", "GET", "/v3/admin/core/loader/current", "--format", "json")
		if conn.code == 0 {
			conns := map[string]any{}
			if json.Unmarshal([]byte(conn.stdout), &conns) == nil && len(conns) > 0 {
				for id := range conns {
					r = run(t, bin, home, "--profile", "it", "api", "POST", "/v3/admin/core/loader/reloadClient", "-p", "connectionId="+id)
					t.Logf("1.3 loader/reloadClient(%s) -> exit=%d stdout=%s stderr=%s", id, r.code, strings.TrimSpace(r.stdout), strings.TrimSpace(r.stderr))
					break
				}
			} else {
				t.Logf("1.3 loader/reloadClient not exercised: no active gRPC connections (%s)", strings.TrimSpace(conn.stdout))
			}
		}
	})
}
