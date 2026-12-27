package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/devcxl/nacos-admin-cli/internal/spec"
)

// FlagInfo is the metadata used for help and schema output.
type FlagInfo struct {
	Name     string   `json:"name"`
	Short    string   `json:"short,omitempty"`
	Type     string   `json:"type,omitempty"`
	Required bool     `json:"required,omitempty"`
	Default  string   `json:"default,omitempty"`
	Usage    string   `json:"usage,omitempty"`
	Enum     []string `json:"enum,omitempty"`
	Global   bool     `json:"global,omitempty"`
}

// ArgInfo describes one positional argument.
type ArgInfo struct {
	Name     string `json:"name"`
	Param    string `json:"param,omitempty"`
	Usage    string `json:"usage,omitempty"`
	Required bool   `json:"required"`
	File     bool   `json:"file,omitempty"`
}

// APIInfo describes the endpoint(s) a command maps to.
type APIInfo struct {
	Chapter    string `json:"chapter"`
	Method     string `json:"method"`
	Path       string `json:"path"`
	Since      string `json:"since,omitempty"`
	Deprecated bool   `json:"deprecated,omitempty"`
}

func globalFlagInfos() []FlagInfo {
	return []FlagInfo{
		{Name: "profile", Type: "string", Usage: "profile 名称（覆盖 NACOS_ADMIN_PROFILE 与 ~/.nacos-admin/current）", Global: true},
		{Name: "config", Type: "string", Usage: "直接指定单个配置文件（忽略 profile 机制）", Global: true},
		{Name: "server", Type: "string", Usage: "Nacos 服务地址，如 http://127.0.0.1:8848/nacos", Global: true},
		{Name: "namespace", Short: "n", Type: "string", Usage: "命名空间 ID（默认 public）", Global: true},
		{Name: "timeout", Type: "string", Usage: "请求超时，如 30s（默认 30s）", Global: true},
		{Name: "format", Type: "string", Default: "toon", Usage: "输出格式：toon|json|yaml|table", Global: true},
		{Name: "select", Type: "string", Usage: "逗号分隔的点号路径，只输出关心的字段", Global: true},
		{Name: "verbose", Type: "bool", Usage: "把脱敏后的请求摘要写到 stderr", Global: true},
		{Name: "dry-run", Type: "bool", Usage: "只输出将要发送的结构化请求，不发送请求", Global: true},
		{Name: "output", Short: "o", Type: "string", Usage: "把响应体写入文件（下载类命令与 api）", Global: true},
		{Name: "username", Type: "string", Usage: "用户名（覆盖 profile/env）", Global: true},
		{Name: "password", Type: "string", Usage: "密码（会写 stderr 警告；推荐 --password-stdin）", Global: true},
		{Name: "password-stdin", Type: "bool", Usage: "从 stdin 第一行读取密码", Global: true},
		{Name: "token-stdin", Type: "bool", Usage: "从 stdin 第一行读取静态 accessToken", Global: true},
	}
}

func displayType(t string) string {
	switch t {
	case "", "bool":
		return ""
	case "json", "jsonbody":
		return "json"
	case "stringSlice", "stringArray":
		return "strings"
	default:
		return t
	}
}

func localFlagInfos(cs *CommandSpec, op *spec.Operation) []FlagInfo {
	var out []FlagInfo
	for _, fd := range cs.Flags {
		fi := FlagInfo{
			Name:     fd.Name,
			Short:    fd.Short,
			Type:     fd.Type,
			Required: fd.Required,
			Default:  fd.Default,
			Usage:    fd.Usage,
		}
		if op != nil && fd.Param != "" {
			if p := op.Param(fd.Param); p != nil {
				fi.Enum = p.Enum
			}
		}
		out = append(out, fi)
	}
	if cs.Paged {
		out = append(out,
			FlagInfo{Name: "page", Type: "int", Usage: "页码（pageNo），默认取 API 默认值"},
			FlagInfo{Name: "page-size", Type: "int", Usage: "每页数量（pageSize）"},
			FlagInfo{Name: "all", Type: "bool", Usage: "自动翻完所有页，输出合并后的 pageItems 数组"},
		)
	}
	return out
}

func apiInfos(cs *CommandSpec) []APIInfo {
	var out []APIInfo
	for _, ch := range cs.Chapters {
		op := spec.ByChapter(ch)
		if op == nil {
			continue
		}
		out = append(out, APIInfo{
			Chapter:    op.Chapter,
			Method:     op.Method,
			Path:       op.Path,
			Since:      op.Since,
			Deprecated: op.Deprecated,
		})
	}
	return out
}

func commandOp(cs *CommandSpec) *spec.Operation {
	if len(cs.Chapters) == 0 {
		return nil
	}
	return spec.ByChapter(cs.Chapters[0])
}

func flagSuffix(fi FlagInfo) string {
	var parts []string
	if fi.Required {
		parts = append(parts, "必填")
	}
	if fi.Default != "" {
		parts = append(parts, "默认: "+fi.Default)
	}
	if len(fi.Enum) > 0 {
		parts = append(parts, "取值: "+strings.Join(fi.Enum, "|"))
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

func writeFlagTable(w io.Writer, flags []FlagInfo) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, fi := range flags {
		var left []string
		if fi.Short != "" {
			left = append(left, "-"+fi.Short+",")
		}
		left = append(left, "--"+fi.Name)
		if t := displayType(fi.Type); t != "" {
			left = append(left, t)
		}
		fmt.Fprintf(tw, "  %s\t%s%s\n", strings.Join(left, " "), fi.Usage, flagSuffix(fi))
	}
	_ = tw.Flush()
}

func (st *runState) helpFunc(cmd *cobra.Command, args []string) {
	w := cmd.OutOrStdout()
	cs := st.specs[cmd]
	switch {
	case cmd == st.root:
		st.printRootHelp(w, cmd)
	case cs == nil:
		fmt.Fprintf(w, "%s\n\n%s", cmd.Short, cmd.UsageString())
	case len(cs.Children) > 0:
		st.printGroupHelp(w, cmd, cs)
	default:
		st.printLeafHelp(w, cmd, cs)
	}
}

func (st *runState) printRootHelp(w io.Writer, root *cobra.Command) {
	_, _ = fmt.Fprintln(w, "nacos-admin — 面向 Agent 的 Nacos 3.x 运维 API CLI")
	_, _ = fmt.Fprintln(w)
	fmt.Fprintln(w, root.Long)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "用法:")
	fmt.Fprintln(w, "  nacos-admin <command> [args] [flags]")
	fmt.Fprintln(w, "  nacos-admin <resource> <verb> [args] [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "命令:")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, c := range root.Commands() {
		if c.Name() == "help" || c.Hidden {
			continue
		}
		cs := st.specs[c]
		summary := c.Short
		tag := ""
		if cs != nil && len(cs.Children) > 0 && cs.CustomRun == nil && len(cs.Chapters) == 0 {
			summary = fmt.Sprintf("%s（%d 个子命令）", summary, countLeaves(cs))
		} else if cs != nil {
			tag = accessTag(cs.Access)
		}
		fmt.Fprintf(tw, "  %s\t%s\t%s\n", c.Name(), tag, summary)
	}
	_ = tw.Flush()
	fmt.Fprintln(w)
	fmt.Fprintln(w, "全局选项:")
	writeFlagTable(w, globalFlagInfos())
	fmt.Fprintln(w)
	fmt.Fprintln(w, "示例:")
	fmt.Fprintln(w, "  nacos-admin profile add default --server http://127.0.0.1:8848/nacos --username nacos --password-stdin")
	fmt.Fprintln(w, "  nacos-admin --server http://127.0.0.1:8848/nacos status")
	fmt.Fprintln(w, "  nacos-admin --format json config get my-data")
	fmt.Fprintln(w, "  nacos-admin schema")
	fmt.Fprintln(w, "  nacos-admin api GET /v3/admin/core/namespace/list")
	fmt.Fprintln(w, "  nacos-admin --version")
}

func countLeaves(cs *CommandSpec) int {
	if len(cs.Children) == 0 {
		return 1
	}
	n := 0
	for _, ch := range cs.Children {
		n += countLeaves(ch)
	}
	return n
}

func accessTag(access string) string {
	if access == "" {
		return ""
	}
	return "[" + access + "]"
}

func (st *runState) printGroupHelp(w io.Writer, cmd *cobra.Command, cs *CommandSpec) {
	path := st.paths[cmd]
	title := "nacos-admin " + path
	if cs.Access != "" {
		title += " " + accessTag(cs.Access)
	}
	title += " — " + cs.Short
	fmt.Fprintln(w, title)
	fmt.Fprintln(w)
	if cs.Long != "" {
		fmt.Fprintln(w, cs.Long)
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "用法:")
	if len(cs.Chapters) > 0 || cs.CustomRun != nil {
		fmt.Fprintf(w, "  %s\n", st.usageHintNoFlags(cmd, cs))
	}
	fmt.Fprintf(w, "  nacos-admin %s <command> [flags]\n", path)
	fmt.Fprintln(w)
	if apis := apiInfos(cs); len(apis) > 0 {
		fmt.Fprintln(w, "对应接口:")
		for _, a := range apis {
			line := fmt.Sprintf("  %s %s %s", a.Chapter, a.Method, a.Path)
			if a.Since != "" {
				line += "  (since " + a.Since + ")"
			}
			if a.Deprecated {
				line += "  [deprecated]"
			}
			fmt.Fprintln(w, line)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "命令:")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, ch := range cs.Children {
		tag := accessTag(ch.Access)
		fmt.Fprintf(tw, "  %s\t%s\t%s\n", childUse(ch), tag, ch.Short)
	}
	_ = tw.Flush()
	fmt.Fprintln(w)
	if len(cs.Flags) > 0 {
		fmt.Fprintln(w, "选项:")
		writeFlagTable(w, localFlagInfos(cs, commandOp(cs)))
		fmt.Fprintln(w)
	}
	if len(cs.Examples) > 0 {
		fmt.Fprintln(w, "示例:")
		for _, ex := range cs.Examples {
			fmt.Fprintln(w, "  "+ex)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "全局选项:")
	writeFlagTable(w, globalFlagInfos())
}

func childUse(cs *CommandSpec) string {
	if cs.Use != "" {
		return cs.Use
	}
	return cs.Name
}

func (st *runState) usageHintNoFlags(cmd *cobra.Command, cs *CommandSpec) string {
	if cs.UsageOverride != "" {
		return cs.UsageOverride
	}
	line := "nacos-admin " + st.paths[cmd]
	for _, a := range cs.Args {
		if a.Optional {
			line += " [" + a.Name + "]"
		} else {
			line += " <" + a.Name + ">"
		}
	}
	line += " [flags]"
	return line
}

func (st *runState) printLeafHelp(w io.Writer, cmd *cobra.Command, cs *CommandSpec) {
	path := st.paths[cmd]
	title := "nacos-admin " + path
	if cs.Access != "" {
		title += " " + accessTag(cs.Access)
	}
	title += " — " + cs.Short
	fmt.Fprintln(w, title)
	fmt.Fprintln(w)
	desc := cs.Long
	if desc == "" {
		desc = cs.Short
	}
	fmt.Fprintln(w, desc)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "用法:")
	fmt.Fprintf(w, "  %s\n", st.usageHintNoFlags(cmd, cs))
	fmt.Fprintln(w)
	if apis := apiInfos(cs); len(apis) > 0 {
		fmt.Fprintln(w, "对应接口:")
		for _, a := range apis {
			line := fmt.Sprintf("  %s %s %s", a.Chapter, a.Method, a.Path)
			if a.Since != "" {
				line += "  (since " + a.Since + ")"
			}
			if a.Deprecated {
				line += "  [deprecated]"
			}
			fmt.Fprintln(w, line)
		}
		fmt.Fprintln(w)
	}
	if len(cs.Args) > 0 {
		fmt.Fprintln(w, "位置参数:")
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		for _, a := range cs.Args {
			suffix := "必填"
			if a.Optional {
				suffix = "可选"
			}
			if a.File {
				suffix += "，本地文件路径"
			}
			fmt.Fprintf(tw, "  <%s>\t%s (%s)\n", a.Name, a.Usage, suffix)
		}
		_ = tw.Flush()
		fmt.Fprintln(w)
	}
	op := commandOp(cs)
	flags := localFlagInfos(cs, op)
	if len(flags) > 0 {
		fmt.Fprintln(w, "选项:")
		writeFlagTable(w, flags)
		fmt.Fprintln(w)
	}
	if cs.Binary {
		fmt.Fprintln(w, "说明:")
		fmt.Fprintln(w, "  该命令返回二进制内容，必须用 -o/--output <file> 指定保存路径；成功后 stdout 只输出文件路径。")
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "全局选项:")
	writeFlagTable(w, globalFlagInfos())
	if len(cs.Examples) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "示例:")
		for _, ex := range cs.Examples {
			fmt.Fprintln(w, "  "+ex)
		}
	}
}
