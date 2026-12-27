package cli

import (
	"strings"
	"testing"
)

func TestUnknownSubcommandHint(t *testing.T) {
	res := runCLI(t, []string{"profile", "bogus"})
	if res.code != 2 || !strings.Contains(res.stderr, "run `nacos-admin profile --help`") {
		t.Errorf("profile unknown command: code=%d stderr=%q", res.code, res.stderr)
	}
	res = runCLI(t, []string{"bogus"})
	if res.code != 2 || !strings.Contains(res.stderr, "run `nacos-admin --help`") {
		t.Errorf("root unknown command: code=%d stderr=%q", res.code, res.stderr)
	}
}
