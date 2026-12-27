package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/devcxl/nacos-admin-cli/internal/apperr"
	"github.com/devcxl/nacos-admin-cli/internal/client"
	"github.com/devcxl/nacos-admin-cli/internal/config"
	"github.com/devcxl/nacos-admin-cli/internal/spec"
)

// Access levels shown in help and schema.
const (
	AccessRead   = "read"
	AccessWrite  = "write"
	AccessDelete = "delete"
)

// PosArg maps a positional argument to an API parameter (or a multipart file).
type PosArg struct {
	Name     string
	Param    string
	Usage    string
	File     bool
	Optional bool
	Choices  []string
}

// FlagDef describes one command flag.
type FlagDef struct {
	Name        string
	Short       string
	Param       string // API parameter name; empty for special flags
	Type        string // string, bool, int, float, stringSlice, stringArray, json, jsonbody
	Required    bool
	Default     string
	SendDefault bool
	FromFile    bool
	Usage       string
	In          string // optional location override: query|form
}

// CommandSpec is the declarative definition of a command.
type CommandSpec struct {
	Name            string
	Use             string
	Short           string
	Long            string
	Access          string
	Chapters        []string
	Examples        []string
	Args            []PosArg
	Flags           []FlagDef
	Table           *TableSpec
	Paged           bool
	PageNoDefault   int
	PageSizeDefault int
	Binary          bool
	UsageOverride   string
	Fixed           map[string]string
	Children        []*CommandSpec
	CustomRun       func(*runContext) error
	ExtraValidate   func(cmd *cobra.Command) error
	Resource        string
}

type runContext struct {
	st   *runState
	cmd  *cobra.Command
	spec *CommandSpec
	args []string
}

func (st *runState) addSpec(parent *cobra.Command, parentPath string, cs *CommandSpec) *cobra.Command {
	use := cs.Use
	if use == "" {
		use = cs.Name
	}
	if cs.Resource == "" {
		if parentSpec := st.specs[parent]; parentSpec != nil {
			cs.Resource = parentSpec.Resource
		}
	}
	if cs.Access == "" && len(cs.Chapters) > 0 {
		if op := spec.ByChapter(cs.Chapters[0]); op != nil {
			cs.Access = deriveAccess(op.Method, cs.Name)
		}
	}
	if op := commandOp(cs); op != nil {
		fillUsage(cs, op)
	}
	cmd := &cobra.Command{
		Use:   use,
		Short: cs.Short,
		Long:  cs.Long,
	}
	switch {
	case cs.CustomRun != nil:
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			return cs.CustomRun(&runContext{st: st, cmd: cmd, spec: cs, args: args})
		}
	case len(cs.Chapters) > 0:
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			return st.runResource(cmd, cs, args)
		}
	default:
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		}
	}
	if len(cs.Children) > 0 {
		if len(cs.Chapters) > 0 || cs.CustomRun != nil {
			cmd.Args = cobra.ArbitraryArgs
		} else {
			cmd.Args = cobra.NoArgs
		}
	}
	for _, fd := range cs.Flags {
		addFlagDef(cmd, fd)
	}
	if cs.Paged {
		cmd.Flags().Int("page", 0, "page number (pageNo); defaults to the API default")
		cmd.Flags().Int("page-size", 0, "page size (pageSize)")
		cmd.Flags().Bool("all", false, "fetch all pages and output a merged pageItems array")
	}
	parent.AddCommand(cmd)
	path := cs.Name
	if parentPath != "" {
		path = parentPath + " " + cs.Name
	}
	st.specs[cmd] = cs
	st.paths[cmd] = path
	for _, ch := range cs.Children {
		st.addSpec(cmd, path, ch)
	}
	return cmd
}

func addFlagDef(cmd *cobra.Command, fd FlagDef) {
	f := cmd.Flags()
	switch fd.Type {
	case "bool":
		def := fd.Default == "true"
		if fd.Short != "" {
			f.BoolP(fd.Name, fd.Short, def, fd.Usage)
		} else {
			f.Bool(fd.Name, def, fd.Usage)
		}
	case "int":
		def, _ := strconv.Atoi(fd.Default)
		if fd.Short != "" {
			f.IntP(fd.Name, fd.Short, def, fd.Usage)
		} else {
			f.Int(fd.Name, def, fd.Usage)
		}
	case "float":
		def, _ := strconv.ParseFloat(fd.Default, 64)
		if fd.Short != "" {
			f.Float64P(fd.Name, fd.Short, def, fd.Usage)
		} else {
			f.Float64(fd.Name, def, fd.Usage)
		}
	case "stringSlice":
		var def []string
		if fd.Default != "" {
			def = strings.Split(fd.Default, ",")
		}
		if fd.Short != "" {
			f.StringSliceP(fd.Name, fd.Short, def, fd.Usage)
		} else {
			f.StringSlice(fd.Name, def, fd.Usage)
		}
	case "stringArray":
		if fd.Short != "" {
			f.StringArrayP(fd.Name, fd.Short, nil, fd.Usage)
		} else {
			f.StringArray(fd.Name, nil, fd.Usage)
		}
	default: // string, json, jsonbody
		if fd.Short != "" {
			f.StringP(fd.Name, fd.Short, fd.Default, fd.Usage)
		} else {
			f.String(fd.Name, fd.Default, fd.Usage)
		}
	}
}

func (st *runState) flagValue(cmd *cobra.Command, fd FlagDef) (string, error) {
	f := cmd.Flags()
	switch fd.Type {
	case "bool":
		v, err := f.GetBool(fd.Name)
		return strconv.FormatBool(v), err
	case "int":
		v, err := f.GetInt(fd.Name)
		return strconv.Itoa(v), err
	case "float":
		v, err := f.GetFloat64(fd.Name)
		return strconv.FormatFloat(v, 'g', -1, 64), err
	case "stringSlice":
		v, err := f.GetStringSlice(fd.Name)
		return strings.Join(v, ","), err
	case "stringArray":
		v, err := f.GetStringArray(fd.Name)
		return strings.Join(v, "\n"), err
	default:
		return f.GetString(fd.Name)
	}
}

func (st *runState) usageHint(cmd *cobra.Command, cs *CommandSpec) string {
	var b strings.Builder
	b.WriteString("usage: nacos-admin ")
	b.WriteString(st.paths[cmd])
	for _, a := range cs.Args {
		b.WriteString(" <" + a.Name + ">")
	}
	for _, fd := range cs.Flags {
		if fd.Required {
			if fd.Type == "bool" {
				b.WriteString(" --" + fd.Name)
			} else {
				b.WriteString(" --" + fd.Name + " <" + fd.Name + ">")
			}
		}
	}
	b.WriteString(" [flags]")
	hint := b.String()
	if len(cs.Examples) > 0 {
		hint += "; example: " + cs.Examples[0]
	}
	return hint
}

func (st *runState) validatePosArgs(cmd *cobra.Command, cs *CommandSpec, args []string) error {
	required := 0
	for _, a := range cs.Args {
		if !a.Optional {
			required++
		}
	}
	if len(args) < required {
		return apperr.Usage(fmt.Sprintf("missing required argument <%s>", cs.Args[len(args)].Name), st.usageHint(cmd, cs))
	}
	if len(args) > len(cs.Args) {
		return apperr.Usage(fmt.Sprintf("unexpected argument %q", args[len(cs.Args)]), st.usageHint(cmd, cs))
	}
	for i, a := range cs.Args {
		if i >= len(args) {
			continue
		}
		if !a.Optional && !a.File && strings.TrimSpace(args[i]) == "" {
			return apperr.Usage(fmt.Sprintf("argument <%s> must not be empty", a.Name), st.usageHint(cmd, cs))
		}
		if len(a.Choices) == 0 {
			continue
		}
		ok := false
		for _, c := range a.Choices {
			if args[i] == c {
				ok = true
				break
			}
		}
		if !ok {
			return apperr.Usage(fmt.Sprintf("invalid <%s> %q (allowed: %s)", a.Name, args[i], strings.Join(a.Choices, ", ")), st.usageHint(cmd, cs))
		}
	}
	return nil
}

func (st *runState) validateRequiredFlags(cmd *cobra.Command, cs *CommandSpec) error {
	for _, fd := range cs.Flags {
		if !fd.Required {
			continue
		}
		changed := cmd.Flags().Changed(fd.Name)
		if !changed {
			if fd.Default != "" {
				continue
			}
			return apperr.Usage(fmt.Sprintf("missing required flag --%s", fd.Name), st.usageHint(cmd, cs))
		}
		if fd.Type == "bool" {
			continue
		}
		if val, err := st.flagValue(cmd, fd); err == nil && strings.TrimSpace(val) == "" {
			return apperr.Usage(fmt.Sprintf("required flag --%s must not be empty", fd.Name), st.usageHint(cmd, cs))
		}
	}
	return nil
}

func deriveAccess(method, name string) string {
	switch method {
	case "GET", "HEAD", "OPTIONS":
		return AccessRead
	case "DELETE":
		return AccessDelete
	}
	if name == "delete" || name == "offline" || name == "stop" {
		return AccessDelete
	}
	return AccessWrite
}

func (st *runState) outputOptions(allowTable bool) (OutputOptions, error) {
	format := strings.ToLower(strings.TrimSpace(st.flagFormat))
	if format == "" {
		format = "toon"
	}
	switch format {
	case "toon", "json", "yaml":
	case "table":
		if !allowTable {
			return OutputOptions{}, apperr.Usage("--format table is not supported for this command", "use --format toon, json or yaml")
		}
	default:
		return OutputOptions{}, apperr.Usage(fmt.Sprintf("unknown output format %q", st.flagFormat), "allowed formats: toon, json, yaml, table")
	}
	sel, err := ParseSelect(st.flagSelect)
	if err != nil {
		return OutputOptions{}, err
	}
	if format == "table" && len(sel) > 0 {
		return OutputOptions{}, apperr.Usage("--select cannot be combined with --format table", "use --format toon|json|yaml with --select")
	}
	return OutputOptions{Format: format, Select: sel}, nil
}

// previewOutputOptions makes --dry-run render the request object itself: the
// response-oriented --select projection and table columns do not apply.
func previewOutputOptions(out OutputOptions) OutputOptions {
	out.Select = nil
	out.Table = nil
	return out
}

func (st *runState) runResource(cmd *cobra.Command, cs *CommandSpec, args []string) error {
	if len(cs.Chapters) == 0 {
		return apperr.Internal("command has no endpoint metadata")
	}
	op := spec.ByChapter(cs.Chapters[0])
	if op == nil {
		return apperr.Internal("unknown endpoint chapter " + cs.Chapters[0])
	}
	if err := st.validatePosArgs(cmd, cs, args); err != nil {
		return err
	}
	if err := st.validateRequiredFlags(cmd, cs); err != nil {
		return err
	}
	if cs.ExtraValidate != nil {
		if err := cs.ExtraValidate(cmd); err != nil {
			return err
		}
	}
	outOpt, err := st.outputOptions(true)
	if err != nil {
		return err
	}
	outOpt.Table = cs.Table

	res, err := st.resolve()
	if err != nil {
		return err
	}
	cl := st.client(res)
	req, err := st.buildRequest(cmd, cs, op, args, res)
	if err != nil {
		return err
	}
	if st.flagDryRun {
		prev := cl.Preview(req)
		b, err := json.Marshal(prev)
		if err != nil {
			return apperr.Internal(fmt.Sprintf("encode dry-run request: %v", err))
		}
		return RenderData(st.app.Stdout, b, previewOutputOptions(outOpt))
	}
	if cs.Binary {
		if st.flagOutput == "" {
			return apperr.Usage("binary response requires -o/--output <file>", "re-run with -o <file> to save the downloaded content")
		}
		req.OutputPath = st.flagOutput
		req.Binary = true
	}
	for i := range req.Files {
		p := st.app.resolvePath(req.Files[i].Path)
		if _, err := os.Stat(p); err != nil {
			return apperr.Usage(fmt.Sprintf("file not found: %s", req.Files[i].Path), "pass a path to an existing file")
		}
		req.Files[i].Path = p
	}
	if cs.Paged && st.pageAll(cmd) {
		data, err := st.runAllPages(cl, cmd, cs, req)
		if err != nil {
			return err
		}
		return RenderData(st.app.Stdout, data, outOpt)
	}
	resp, err := cl.Do(context.Background(), req)
	if err != nil {
		return st.enrichError(err, cs)
	}
	return st.renderResponse(resp, outOpt)
}

func (st *runState) pageAll(cmd *cobra.Command) bool {
	if cmd.Flags().Lookup("all") == nil {
		return false
	}
	v, _ := cmd.Flags().GetBool("all")
	return v
}

func (st *runState) paramLocation(op *spec.Operation, p *spec.Param, override string) string {
	if override != "" {
		return override
	}
	if p.In == "path" {
		return "path"
	}
	if op.HasJSONBody || op.HasMultipart || op.Method == "GET" || op.Method == "DELETE" || op.Method == "HEAD" {
		return "query"
	}
	return "form"
}

func (st *runState) setParam(req *client.Request, op *spec.Operation, name, value, locOverride string) error {
	p := op.Param(name)
	if p == nil {
		return apperr.Internal(fmt.Sprintf("parameter %q is not declared for %s %s", name, op.Method, op.Path))
	}
	loc := st.paramLocation(op, p, locOverride)
	if loc == "path" {
		req.Path = strings.ReplaceAll(req.Path, "{"+p.Name+"}", url.PathEscape(value))
		return nil
	}
	if loc == "query" {
		req.Query.Add(p.Name, value)
	} else {
		req.Form.Add(p.Name, value)
	}
	return nil
}

func (st *runState) buildRequest(cmd *cobra.Command, cs *CommandSpec, op *spec.Operation, args []string, res *config.Resolved) (client.Request, error) {
	req := client.Request{
		Method:    op.Method,
		Path:      op.Path,
		Query:     url.Values{},
		Form:      url.Values{},
		Anonymous: !op.Security,
	}
	for i, a := range cs.Args {
		if i >= len(args) {
			break
		}
		if a.File {
			req.Files = append(req.Files, client.FilePart{Field: a.Param, Path: args[i]})
			continue
		}
		if a.Param == "" {
			continue
		}
		if err := st.setParam(&req, op, a.Param, args[i], ""); err != nil {
			return req, err
		}
	}
	for _, fd := range cs.Flags {
		changed := cmd.Flags().Changed(fd.Name)
		if !changed && !fd.SendDefault {
			continue
		}
		val, err := st.flagValue(cmd, fd)
		if err != nil {
			return req, apperr.Usage(fmt.Sprintf("read flag --%s: %v", fd.Name, err), "")
		}
		if fd.Type == "jsonbody" {
			body, err := st.readJSONArg(val, "--"+fd.Name)
			if err != nil {
				return req, err
			}
			req.JSONBody = body
			continue
		}
		if fd.FromFile {
			text, err := st.readTextArg(val, "--"+fd.Name)
			if err != nil {
				return req, err
			}
			val = text
		}
		if fd.Param == "" {
			continue
		}
		if fd.Type == "json" {
			v, err := st.normalizeJSONString(val, "--"+fd.Name)
			if err != nil {
				return req, err
			}
			val = v
		}
		if p := op.Param(fd.Param); p != nil && len(p.Enum) > 0 && changed {
			ok := false
			for _, allowed := range p.Enum {
				if val == allowed {
					ok = true
					break
				}
			}
			if !ok {
				return req, apperr.Usage(fmt.Sprintf("invalid value %q for --%s (allowed: %s)", val, fd.Name, strings.Join(p.Enum, ", ")), st.usageHint(cmd, cs))
			}
		}
		if err := st.setParam(&req, op, fd.Param, val, fd.In); err != nil {
			return req, err
		}
	}
	for k, v := range cs.Fixed {
		if err := st.setParam(&req, op, k, v, ""); err != nil {
			return req, err
		}
	}
	if cs.Paged {
		if err := st.applyPager(cmd, cs, &req); err != nil {
			return req, err
		}
	}
	if op.HasParam("namespaceId") {
		p := op.Param("namespaceId")
		loc := st.paramLocation(op, p, "")
		switch loc {
		case "path":
			if strings.Contains(req.Path, "{namespaceId}") {
				req.Path = strings.ReplaceAll(req.Path, "{namespaceId}", url.PathEscape(res.Namespace))
			}
		case "query":
			if _, ok := req.Query["namespaceId"]; !ok {
				req.Query.Set("namespaceId", res.Namespace)
			}
		default:
			if _, ok := req.Form["namespaceId"]; !ok {
				req.Form.Set("namespaceId", res.Namespace)
			}
		}
	}
	return req, nil
}

func (st *runState) applyPager(cmd *cobra.Command, cs *CommandSpec, req *client.Request) error {
	f := cmd.Flags()
	all, _ := f.GetBool("all")
	page, _ := f.GetInt("page")
	size, _ := f.GetInt("page-size")
	pageChanged := f.Changed("page")
	sizeChanged := f.Changed("page-size")
	if all && pageChanged {
		return apperr.Usage("--all cannot be combined with --page", "use --all to fetch every page, or --page for a single page")
	}
	if pageChanged && page < 1 {
		return apperr.Usage("--page must be >= 1", "")
	}
	if sizeChanged && size < 1 {
		return apperr.Usage("--page-size must be >= 1", "")
	}
	if all {
		if !sizeChanged {
			size = cs.PageSizeDefault
			if size <= 0 {
				size = 100
			}
		}
		req.Query.Set("pageNo", "1")
		req.Query.Set("pageSize", strconv.Itoa(size))
		return nil
	}
	if pageChanged {
		req.Query.Set("pageNo", strconv.Itoa(page))
	} else if cs.PageNoDefault > 0 {
		req.Query.Set("pageNo", strconv.Itoa(cs.PageNoDefault))
	}
	if sizeChanged {
		req.Query.Set("pageSize", strconv.Itoa(size))
	} else if cs.PageSizeDefault > 0 {
		req.Query.Set("pageSize", strconv.Itoa(cs.PageSizeDefault))
	}
	return nil
}

func cloneValues(v url.Values) url.Values {
	out := url.Values{}
	for k, vals := range v {
		out[k] = append([]string(nil), vals...)
	}
	return out
}

func (st *runState) runAllPages(cl *client.Client, cmd *cobra.Command, cs *CommandSpec, req client.Request) (json.RawMessage, error) {
	const maxPages = 1000
	pageSize := cs.PageSizeDefault
	if pageSize <= 0 {
		pageSize = 100
	}
	if v, _ := cmd.Flags().GetInt("page-size"); cmd.Flags().Changed("page-size") && v > 0 {
		pageSize = v
	}
	var items []json.RawMessage
	for pageNo := 1; ; pageNo++ {
		if pageNo > maxPages {
			return nil, apperr.Business(fmt.Sprintf("pagination exceeded %d pages without reaching the end", maxPages),
				"refusing to return truncated data; use a larger --page-size or fetch with --page")
		}
		q := cloneValues(req.Query)
		q.Set("pageNo", strconv.Itoa(pageNo))
		q.Set("pageSize", strconv.Itoa(pageSize))
		r := req
		r.Query = q
		resp, err := cl.Do(context.Background(), r)
		if err != nil {
			return nil, st.enrichError(err, cs)
		}
		if resp.NonJSON {
			return nil, apperr.Internal("paged response was not JSON")
		}
		trimmed := bytes.TrimSpace(resp.Data)
		if len(trimmed) > 0 && trimmed[0] == '[' {
			var arr []json.RawMessage
			if err := json.Unmarshal(trimmed, &arr); err != nil {
				return nil, apperr.Internal(fmt.Sprintf("decode page items: %v", err))
			}
			items = append(items, arr...)
			break
		}
		var page struct {
			TotalCount     *int              `json:"totalCount"`
			PageNumber     *int              `json:"pageNumber"`
			PagesAvailable *int              `json:"pagesAvailable"`
			PageItems      []json.RawMessage `json:"pageItems"`
		}
		if err := json.Unmarshal(trimmed, &page); err != nil {
			return nil, apperr.Internal(fmt.Sprintf("decode page object: %v", err))
		}
		if page.PageNumber != nil && *page.PageNumber != pageNo {
			return nil, apperr.Business(fmt.Sprintf("server returned page %d when page %d was requested", *page.PageNumber, pageNo),
				"refusing to merge duplicate pages; check the server's pagination support or use --page")
		}
		items = append(items, page.PageItems...)
		if len(page.PageItems) == 0 {
			break
		}
		if page.TotalCount != nil && len(items) >= *page.TotalCount {
			break
		}
		if page.PagesAvailable != nil {
			if pageNo >= *page.PagesAvailable {
				break
			}
		} else if page.TotalCount == nil && len(page.PageItems) < pageSize {
			break
		}
	}
	if items == nil {
		items = []json.RawMessage{}
	}
	buf := bytes.NewBufferString("[")
	for i, it := range items {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.Write(it)
	}
	buf.WriteByte(']')
	return json.RawMessage(buf.Bytes()), nil
}

func (st *runState) renderResponse(resp *client.Response, outOpt OutputOptions) error {
	if resp.SavedPath != "" {
		_, err := fmt.Fprintln(st.app.Stdout, resp.SavedPath)
		return err
	}
	if resp.NonJSON {
		_, err := st.app.Stdout.Write(resp.Raw)
		return err
	}
	return RenderData(st.app.Stdout, resp.Data, outOpt)
}

func (st *runState) readJSONArg(arg, flagName string) ([]byte, error) {
	var raw []byte
	var err error
	switch {
	case arg == "-":
		raw, err = io.ReadAll(st.stdinReader())
	case strings.HasPrefix(arg, "@"):
		p := st.app.resolvePath(strings.TrimPrefix(arg, "@"))
		raw, err = os.ReadFile(p)
	default:
		raw = []byte(arg)
	}
	if err != nil {
		return nil, apperr.Usage(fmt.Sprintf("cannot read JSON for %s: %v", flagName, err), "pass inline JSON, @file.json, or - to read stdin")
	}
	if !json.Valid(raw) {
		return nil, apperr.Usage(fmt.Sprintf("invalid JSON for %s", flagName), "pass valid JSON inline, @file.json, or - to read stdin")
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return nil, apperr.Usage(fmt.Sprintf("invalid JSON for %s: %v", flagName, err), "pass valid JSON inline, @file.json, or - to read stdin")
	}
	return buf.Bytes(), nil
}

// readTextArg resolves a free-text flag value: "-" reads stdin, "@file" reads a
// file, "@@text" is the literal text starting with '@', anything else is inline.
func (st *runState) readTextArg(arg, flagName string) (string, error) {
	switch {
	case arg == "-":
		raw, err := io.ReadAll(st.stdinReader())
		if err != nil {
			return "", apperr.Usage(fmt.Sprintf("cannot read %s from stdin: %v", flagName, err), "pass inline text, @file, or - to read stdin")
		}
		return string(raw), nil
	case strings.HasPrefix(arg, "@@"):
		return arg[1:], nil
	case strings.HasPrefix(arg, "@"):
		file := strings.TrimPrefix(arg, "@")
		raw, err := os.ReadFile(st.app.resolvePath(file))
		if err != nil {
			return "", apperr.Usage(fmt.Sprintf("cannot read %s from file %s: %v", flagName, file, err), "pass inline text, @file, or - to read stdin")
		}
		return string(raw), nil
	default:
		return arg, nil
	}
}

func (st *runState) normalizeJSONString(arg, flagName string) (string, error) {
	b, err := st.readJSONArg(arg, flagName)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

var notFoundRe = regexp.MustCompile(`(?i)(not exist|not found|does not exist|no such|不存在)`)

func (st *runState) enrichError(err error, cs *CommandSpec) error {
	ae, ok := apperr.As(err)
	if !ok {
		return err
	}
	if ae.Hint == "" && ae.Category == apperr.CategoryBusiness && notFoundRe.MatchString(ae.Message) {
		resource := cs.Resource
		if resource == "" {
			resource = cs.Name
		}
		ae.Hint = fmt.Sprintf("the resource may not exist; run `nacos-admin %s list` to find valid identifiers", resource)
	}
	return err
}
