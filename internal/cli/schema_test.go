package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/devcxl/nacos-admin-cli/internal/spec"
)

func TestSchemaJSON(t *testing.T) {
	res := runCLI(t, []string{"schema", "--format", "json"})
	if res.code != 0 {
		t.Fatalf("exit=%d stderr=%s", res.code, res.stderr)
	}
	var root struct {
		GlobalFlags []FlagInfo `json:"global_flags"`
		Commands    []struct {
			Name     string `json:"name"`
			Access   string `json:"access"`
			Commands []struct {
				Name   string `json:"name"`
				Access string `json:"access"`
			} `json:"commands"`
		} `json:"commands"`
	}
	if err := json.Unmarshal([]byte(res.stdout), &root); err != nil {
		t.Fatalf("schema JSON invalid: %v\n%s", err, res.stdout)
	}
	if len(root.GlobalFlags) < 10 {
		t.Errorf("global_flags = %d", len(root.GlobalFlags))
	}
	names := map[string]bool{}
	for _, c := range root.Commands {
		names[c.Name] = true
	}
	for _, want := range []string{"namespace", "plugin", "node", "status", "config", "service", "instance", "client", "mcp", "agentcard", "prompt", "skill", "agentspec", "pipeline", "import", "agent", "api", "profile", "schema", "version"} {
		if !names[want] {
			t.Errorf("schema missing top-level command %q", want)
		}
	}

	res = runCLI(t, []string{"schema", "config", "get", "--format", "json"})
	if res.code != 0 {
		t.Fatalf("schema config get exit=%d stderr=%s", res.code, res.stderr)
	}
	var got struct {
		Command struct {
			Name     string     `json:"name"`
			Path     string     `json:"path"`
			Summary  string     `json:"summary"`
			Usage    string     `json:"usage"`
			Access   string     `json:"access"`
			Since    string     `json:"since"`
			Args     []ArgInfo  `json:"args"`
			Flags    []FlagInfo `json:"flags"`
			API      []APIInfo  `json:"api"`
			Examples []string   `json:"examples"`
		} `json:"command"`
		GlobalFlags []FlagInfo `json:"global_flags"`
	}
	if err := json.Unmarshal([]byte(res.stdout), &got); err != nil {
		t.Fatalf("schema node invalid: %v\n%s", err, res.stdout)
	}
	n := got.Command
	if n.Name != "get" || n.Path != "config get" || n.Access != "read" || n.Since != "3.0.0" {
		t.Errorf("node = %+v", n)
	}
	if !strings.Contains(n.Usage, "nacos-admin config get <dataId>") {
		t.Errorf("usage = %q", n.Usage)
	}
	if len(n.Args) != 1 || n.Args[0].Name != "dataId" || !n.Args[0].Required {
		t.Errorf("args = %+v", n.Args)
	}
	foundGroup := false
	for _, f := range n.Flags {
		if f.Name == "group" {
			foundGroup = !f.Required && f.Type == "string" && f.Default == "DEFAULT_GROUP" && f.Short == "g"
		}
	}
	if !foundGroup {
		t.Errorf("flags = %+v", n.Flags)
	}
	if len(n.API) != 1 || n.API[0].Chapter != "3.1" || n.API[0].Method != "GET" || n.API[0].Path != "/v3/admin/cs/config" {
		t.Errorf("api = %+v", n.API)
	}
	if len(got.GlobalFlags) == 0 || len(n.Examples) == 0 {
		t.Errorf("missing global flags or examples")
	}
}

func TestSchemaTOONAndErrors(t *testing.T) {
	res := runCLI(t, []string{"schema"})
	if res.code != 0 {
		t.Fatalf("schema exit=%d stderr=%s", res.code, res.stderr)
	}
	for _, want := range []string{"global_flags", "commands", "namespace", "config", "status", "api"} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("schema toon missing %q", want)
		}
	}
	// schema must not require a server
	res = runCLI(t, []string{"schema", "status", "liveness", "--format", "json"})
	if res.code != 0 || !strings.Contains(res.stdout, `"chapter":"1.20"`) {
		t.Errorf("schema status liveness: code=%d stdout=%s stderr=%s", res.code, res.stdout, res.stderr)
	}
	res = runCLI(t, []string{"schema", "config", "nope"})
	if res.code != 2 || !strings.Contains(res.stderr, "unknown command path: config nope") {
		t.Errorf("schema unknown: code=%d stderr=%q", res.code, res.stderr)
	}
	res = runCLI(t, []string{"schema", "--format", "table"})
	if res.code != 2 || !strings.Contains(res.stderr, "table is not supported") {
		t.Errorf("schema table: code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestSchemaConsistencyWithOperationTable(t *testing.T) {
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
	leaves := 0
	var walk func(n *SchemaNode)
	walk = func(n *SchemaNode) {
		if len(n.Commands) > 0 {
			for _, c := range n.Commands {
				walk(c)
			}
			return
		}
		leaves++
		if n.Summary == "" || n.Usage == "" {
			t.Errorf("leaf %s missing summary/usage", n.Path)
		}
		if len(n.API) > 0 {
			if n.Access != AccessRead && n.Access != AccessWrite && n.Access != AccessDelete {
				t.Errorf("leaf %s access = %q", n.Path, n.Access)
			}
			for _, a := range n.API {
				op := spec.ByChapter(a.Chapter)
				if op == nil {
					t.Errorf("leaf %s references unknown chapter %s", n.Path, a.Chapter)
					continue
				}
				if op.Method != a.Method || op.Path != a.Path {
					t.Errorf("leaf %s api %s %s %s disagrees with spec %s %s", n.Path, a.Chapter, a.Method, a.Path, op.Method, op.Path)
				}
				if a.Since == "" {
					t.Errorf("leaf %s api %s missing since", n.Path, a.Chapter)
				}
				if n.Since == "" {
					t.Errorf("leaf %s missing since", n.Path)
				}
				switch op.Method {
				case "GET":
					if n.Access != AccessRead {
						t.Errorf("leaf %s GET access = %s", n.Path, n.Access)
					}
				case "DELETE":
					if n.Access != AccessDelete {
						t.Errorf("leaf %s DELETE access = %s", n.Path, n.Access)
					}
				}
			}
		}
		if n.Name == "offline" && n.Access != AccessDelete {
			t.Errorf("offline access = %q", n.Access)
		}
	}
	for i := range root.Commands {
		walk(&root.Commands[i])
	}
	if leaves < 90 {
		t.Errorf("expected a large command tree, found %d leaves", leaves)
	}
	// Every spec operation chapter must be unique and resolvable; spot check that
	// the full documented surface is reachable through resource commands or api.
	if len(spec.Operations()) != 195 {
		t.Errorf("operations = %d", len(spec.Operations()))
	}
}
