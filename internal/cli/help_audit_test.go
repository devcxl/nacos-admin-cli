package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAllCommandHelp(t *testing.T) {
	res := runCLI(t, []string{"schema", "--format", "json"})
	if res.code != 0 {
		t.Fatalf("schema exit=%d stderr=%s", res.code, res.stderr)
	}
	var root struct {
		Commands []SchemaNode `json:"commands"`
	}
	if err := json.Unmarshal([]byte(res.stdout), &root); err != nil {
		t.Fatal(err)
	}
	var walk func(n *SchemaNode, path []string)
	walk = func(n *SchemaNode, path []string) {
		path = append(path, n.Name)
		if len(n.Commands) > 0 {
			h := runCLI(t, append(append([]string{}, path...), "--help"))
			if h.code != 0 {
				t.Errorf("%s --help exit=%d stderr=%q", strings.Join(path, " "), h.code, h.stderr)
				return
			}
			// Cobra built-ins (completion) use their stock help text.
			if n.Access == "" && len(n.API) == 0 && len(n.Flags) == 0 {
				return
			}
			for _, want := range []string{"用法:", "命令:", "全局选项:"} {
				if !strings.Contains(h.stdout, want) {
					t.Errorf("%s --help missing %q", strings.Join(path, " "), want)
				}
			}
			if n.Access != "" && !strings.Contains(h.stdout, "["+n.Access+"]") {
				t.Errorf("%s --help missing [%s]", strings.Join(path, " "), n.Access)
			}
			for _, ch := range n.Commands {
				walk(ch, path)
			}
			return
		}
		h := runCLI(t, append(append([]string{}, path...), "--help"))
		if h.code != 0 {
			t.Errorf("%s --help exit=%d stderr=%q", strings.Join(path, " "), h.code, h.stderr)
			return
		}
		// Cobra built-ins (completion/help) use their stock help text.
		if n.Access == "" && len(n.API) == 0 && len(n.Examples) == 0 {
			return
		}
		for _, want := range []string{"用法:", "全局选项:", "示例:"} {
			if !strings.Contains(h.stdout, want) {
				t.Errorf("%s --help missing %q:\n%s", strings.Join(path, " "), want, h.stdout)
			}
		}
		if n.Access != "" && !strings.Contains(h.stdout, "["+n.Access+"]") {
			t.Errorf("%s --help missing access tag [%s]", strings.Join(path, " "), n.Access)
		}
		if len(n.API) > 0 {
			if !strings.Contains(h.stdout, "对应接口:") {
				t.Errorf("%s --help missing 对应接口", strings.Join(path, " "))
			}
			for _, a := range n.API {
				line := a.Chapter + " " + a.Method + " " + a.Path
				if !strings.Contains(h.stdout, line) {
					t.Errorf("%s --help missing endpoint %q", strings.Join(path, " "), line)
				}
			}
			if len(n.Args) > 0 && !strings.Contains(h.stdout, "位置参数:") {
				t.Errorf("%s --help missing 位置参数", strings.Join(path, " "))
			}
		}
		if len(n.Examples) == 0 {
			t.Errorf("%s has no examples", strings.Join(path, " "))
		}
	}
	for i := range root.Commands {
		walk(&root.Commands[i], nil)
	}
}
