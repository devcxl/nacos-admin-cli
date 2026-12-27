package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/devcxl/nacos-admin-cli/internal/apperr"
)

// SchemaNode is the machine-readable metadata for one command.
type SchemaNode struct {
	Name        string        `json:"name"`
	Path        string        `json:"path"`
	Summary     string        `json:"summary"`
	Description string        `json:"description,omitempty"`
	Usage       string        `json:"usage"`
	Access      string        `json:"access,omitempty"`
	Args        []ArgInfo     `json:"args,omitempty"`
	Flags       []FlagInfo    `json:"flags,omitempty"`
	API         []APIInfo     `json:"api,omitempty"`
	Since       string        `json:"since,omitempty"`
	Examples    []string      `json:"examples,omitempty"`
	Commands    []*SchemaNode `json:"commands,omitempty"`
}

func schemaUsage(path string, cs *CommandSpec) string {
	if cs.UsageOverride != "" {
		return cs.UsageOverride
	}
	line := "nacos-admin " + path
	for _, a := range cs.Args {
		if a.Optional {
			line += " [" + a.Name + "]"
		} else {
			line += " <" + a.Name + ">"
		}
	}
	return line + " [flags]"
}

func buildSchemaNode(cs *CommandSpec, path string) *SchemaNode {
	op := commandOp(cs)
	node := &SchemaNode{
		Name:        cs.Name,
		Path:        path,
		Summary:     cs.Short,
		Description: cs.Long,
		Usage:       schemaUsage(path, cs),
		Access:      cs.Access,
		Examples:    cs.Examples,
	}
	if op != nil {
		node.Since = op.Since
	}
	for _, a := range cs.Args {
		node.Args = append(node.Args, ArgInfo{Name: a.Name, Param: a.Param, Usage: a.Usage, Required: !a.Optional, File: a.File})
	}
	node.Flags = localFlagInfos(cs, op)
	node.API = apiInfos(cs)
	for _, ch := range cs.Children {
		node.Commands = append(node.Commands, buildSchemaNode(ch, path+" "+ch.Name))
	}
	return node
}

// buildCobraSchemaNode covers built-in cobra commands (help, completion) that
// have no CommandSpec, so `schema` really returns the full command tree.
func buildCobraSchemaNode(c *cobra.Command, path string) *SchemaNode {
	node := &SchemaNode{
		Name:    c.Name(),
		Path:    path,
		Summary: c.Short,
		Usage:   c.UseLine(),
	}
	for _, ch := range c.Commands() {
		if ch.Hidden || ch.Name() == "help" {
			continue
		}
		node.Commands = append(node.Commands, buildCobraSchemaNode(ch, path+" "+ch.Name()))
	}
	return node
}

func builtinCompletionNode() *SchemaNode {
	node := &SchemaNode{
		Name:    "completion",
		Path:    "completion",
		Summary: "Generate the autocompletion script for the specified shell",
		Usage:   "nacos-admin completion [command] [flags]",
	}
	for _, shell := range []string{"bash", "fish", "powershell", "zsh"} {
		node.Commands = append(node.Commands, &SchemaNode{
			Name:    shell,
			Path:    "completion " + shell,
			Summary: "Generate the autocompletion script for " + shell,
			Usage:   "nacos-admin completion " + shell + " [flags]",
		})
	}
	return node
}

func schemaSpec() *CommandSpec {
	return &CommandSpec{
		Name:          "schema",
		Use:           "schema [command...]",
		Short:         "输出命令树机器可读元数据（纯本地，不发请求）",
		Long:          "输出命令树元数据：名称、摘要、位置参数、flag、access 属性、对应 API 端点（章节号/方法/路径）与 since 版本。\n不带参数输出全量命令树（顶层含 global_flags 与 commands）；带命令路径（如 schema config get）只输出该命令节点。默认 TOON，可用 --format json 或 yaml。",
		UsageOverride: "nacos-admin schema [command...] [flags]",
		Examples:      []string{"nacos-admin schema", "nacos-admin --format json schema config get", "nacos-admin schema prompt"},
		CustomRun:     runSchema,
	}
}

func runSchema(rc *runContext) error {
	st := rc.st
	outOpt, err := st.outputOptions(false)
	if err != nil {
		return err
	}
	var tops []*SchemaNode
	seen := map[string]bool{}
	for _, c := range st.root.Commands() {
		cs := st.specs[c]
		if cs == nil {
			seen[c.Name()] = true
			tops = append(tops, buildCobraSchemaNode(c, c.Name()))
			continue
		}
		seen[c.Name()] = true
		tops = append(tops, buildSchemaNode(cs, cs.Name))
	}
	if !seen["completion"] {
		tops = append(tops, builtinCompletionNode())
	}
	if !seen["help"] {
		tops = append(tops, &SchemaNode{
			Name:    "help",
			Path:    "help",
			Summary: "Help about any command",
			Usage:   "nacos-admin help [command] [flags]",
		})
	}
	var payload any
	if len(rc.args) == 0 {
		payload = map[string]any{
			"global_flags": globalFlagInfos(),
			"commands":     tops,
		}
	} else {
		list := tops
		var node *SchemaNode
		for i, name := range rc.args {
			var found *SchemaNode
			for _, n := range list {
				if n.Name == name {
					found = n
					break
				}
			}
			if found == nil {
				return apperr.Usage(fmt.Sprintf("unknown command path: %s", strings.Join(rc.args[:i+1], " ")),
					"run `nacos-admin schema` to list all commands")
			}
			node = found
			list = found.Commands
		}
		payload = map[string]any{
			"global_flags": globalFlagInfos(),
			"command":      node,
		}
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return apperr.Internal(fmt.Sprintf("encode schema: %v", err))
	}
	return RenderData(st.app.Stdout, b, outOpt)
}
