package cli

import "testing"

func TestVersionFlag(t *testing.T) {
	res := runCLI(t, []string{"--version"})
	if res.code != 0 || res.stdout != "nacos-admin test\n" {
		t.Fatalf("--version: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
}
