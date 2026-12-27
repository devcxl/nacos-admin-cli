package cli

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/devcxl/nacos-admin-cli/internal/apperr"
	"github.com/devcxl/nacos-admin-cli/internal/spec"
)

func (st *runState) topSpecs() []*CommandSpec {
	return []*CommandSpec{
		namespaceSpec(),
		pluginSpec(),
		nodeSpec(),
		statusSpec(),
		configSpec(),
		serviceSpec(),
		instanceSpec(),
		clientSpec(),
		mcpSpec(),
		agentcardSpec(),
		promptSpec(),
		skillSpec(),
		agentspecSpec(),
		pipelineSpec(),
		importSpec(),
		agentSpec(),
		apiSpec(),
		profileSpec(),
		schemaSpec(),
		versionSpec(),
	}
}

// ---- builder helpers ----

func cmd(name, short, chapter string) *CommandSpec {
	cs := &CommandSpec{Name: name, Use: name, Short: short}
	if chapter != "" {
		cs.Chapters = []string{chapter}
	}
	return cs
}

func (cs *CommandSpec) use(u string) *CommandSpec      { cs.Use = u; return cs }
func (cs *CommandSpec) long(s string) *CommandSpec     { cs.Long = s; return cs }
func (cs *CommandSpec) resource(s string) *CommandSpec { cs.Resource = s; return cs }

func (cs *CommandSpec) arg(name, param, usage string) *CommandSpec {
	cs.Args = append(cs.Args, PosArg{Name: name, Param: param, Usage: usage})
	return cs
}

func (cs *CommandSpec) optArg(name, param, usage string, choices ...string) *CommandSpec {
	cs.Args = append(cs.Args, PosArg{Name: name, Param: param, Usage: usage, Optional: true, Choices: choices})
	return cs
}

func (cs *CommandSpec) fileArg(name, param, usage string) *CommandSpec {
	cs.Args = append(cs.Args, PosArg{Name: name, Param: param, Usage: usage, File: true})
	return cs
}

func (cs *CommandSpec) flag(flags ...FlagDef) *CommandSpec {
	cs.Flags = append(cs.Flags, flags...)
	return cs
}

func (cs *CommandSpec) examples(ex ...string) *CommandSpec {
	cs.Examples = append(cs.Examples, ex...)
	return cs
}

func (cs *CommandSpec) table(cols ...Column) *CommandSpec {
	cs.Table = &TableSpec{Columns: cols}
	return cs
}

func (cs *CommandSpec) mapTable() *CommandSpec {
	cs.Table = &TableSpec{Columns: []Column{{Header: "key", Path: "key"}, {Header: "value", Path: "value"}}, Mode: "map"}
	return cs
}

func (cs *CommandSpec) fixed(kv ...string) *CommandSpec {
	if cs.Fixed == nil {
		cs.Fixed = map[string]string{}
	}
	for i := 0; i+1 < len(kv); i += 2 {
		cs.Fixed[kv[i]] = kv[i+1]
	}
	return cs
}

func (cs *CommandSpec) paged(noDefault, sizeDefault int) *CommandSpec {
	cs.Paged = true
	cs.PageNoDefault = noDefault
	cs.PageSizeDefault = sizeDefault
	return cs
}

func (cs *CommandSpec) binary() *CommandSpec { cs.Binary = true; return cs }

func group(name, short string, children ...*CommandSpec) *CommandSpec {
	cs := &CommandSpec{Name: name, Use: name, Short: short}
	cs.Children = children
	return cs
}

func col(header, path string) Column { return Column{Header: header, Path: path} }

func fStr(name, param, usage string) FlagDef {
	return FlagDef{Name: name, Param: param, Type: "string", Usage: usage}
}

// fGroup is the shared --group/-g flag used by config and naming commands.
func fGroup(param, usage string) FlagDef {
	return FlagDef{Name: "group", Short: "g", Param: param, Type: "string", Usage: usage}
}

// fGroupDef is --group/-g with a default that is always sent to the server.
func fGroupDef(param, def, usage string) FlagDef {
	return FlagDef{Name: "group", Short: "g", Param: param, Type: "string", Default: def, SendDefault: true, Usage: usage}
}

// fText is a free-text flag that also accepts @file and - (stdin).
func fText(name, param, usage string) FlagDef {
	return FlagDef{Name: name, Param: param, Type: "string", FromFile: true, Usage: usage}
}

func fBool(name, param, usage string) FlagDef {
	return FlagDef{Name: name, Param: param, Type: "bool", Usage: usage}
}

func fBoolDef(name, param, usage string, def bool) FlagDef {
	fd := fBool(name, param, usage)
	if def {
		fd.Default = "true"
	}
	return fd
}

func fInt(name, param, usage string) FlagDef {
	return FlagDef{Name: name, Param: param, Type: "int", Usage: usage}
}

func fFloat(name, param, usage string) FlagDef {
	return FlagDef{Name: name, Param: param, Type: "float", Usage: usage}
}

func fJSON(name, param, usage string) FlagDef {
	return FlagDef{Name: name, Param: param, Type: "json", Usage: usage}
}

func fSlice(name, param, usage string) FlagDef {
	return FlagDef{Name: name, Param: param, Type: "stringSlice", Usage: usage}
}

func fBody(usage string) FlagDef {
	return FlagDef{Name: "body", Type: "jsonbody", Required: true, Usage: usage}
}

func req(fd FlagDef) FlagDef { fd.Required = true; return fd }
func def(fd FlagDef, d string) FlagDef {
	fd.Default = d
	return fd
}

// requireOneOf builds an ExtraValidate hook that requires at least one of the
// named string flags to be set to a non-empty value.
func requireOneOf(names ...string) func(*cobra.Command) error {
	return func(cmd *cobra.Command) error {
		for _, n := range names {
			if !cmd.Flags().Changed(n) {
				continue
			}
			if v, err := cmd.Flags().GetString(n); err == nil && strings.TrimSpace(v) != "" {
				return nil
			}
		}
		flags := make([]string, len(names))
		for i, n := range names {
			flags[i] = "--" + n
		}
		return apperr.Usage(fmt.Sprintf("one of %s is required", strings.Join(flags, " or ")), "pass "+strings.Join(flags, " or "))
	}
}

// fillUsage derives flag/arg usage text from the operation metadata when the
// spec left it empty.
func fillUsage(cs *CommandSpec, op *spec.Operation) {
	for i := range cs.Flags {
		fd := &cs.Flags[i]
		if fd.Usage == "" && fd.Param != "" {
			if p := op.Param(fd.Param); p != nil {
				fd.Usage = shortDesc(p.Description, fd.Name)
			}
		}
		if fd.Usage == "" {
			fd.Usage = fd.Name
		}
	}
	for i := range cs.Args {
		a := &cs.Args[i]
		if a.Usage == "" && a.Param != "" && !a.File {
			if p := op.Param(a.Param); p != nil {
				a.Usage = shortDesc(p.Description, a.Name)
			}
		}
	}
}

func shortDesc(s, fallback string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback
	}
	s = strings.ReplaceAll(s, "`", "")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.Join(strings.Fields(s), " ")
	const maxRunes = 90
	if utf8.RuneCountInString(s) > maxRunes {
		r := []rune(s)
		s = string(r[:maxRunes]) + "…"
	}
	return s
}
