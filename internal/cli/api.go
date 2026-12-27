package cli

import (
	"context"
	"fmt"
	"net/url"
	"os"
	stdpath "path"
	"strings"

	"github.com/devcxl/nacos-admin-cli/internal/apperr"
	"github.com/devcxl/nacos-admin-cli/internal/client"
	"github.com/devcxl/nacos-admin-cli/internal/spec"
)

func apiSpec() *CommandSpec {
	return &CommandSpec{
		Name:          "api",
		Use:           "api [METHOD] <path>",
		Short:         "调用任意 /v3/admin/* 接口（逃生舱）",
		Long:          "直接调用任何 Nacos 3.x 运维 API。METHOD 省略时默认 GET；path 必须以 /v3/admin/ 开头，带 /nacos 前缀会自动剥离。\n-p/--param 按方法自动路由（GET/DELETE 进 query，POST/PUT 进 form；使用 --json 或 -F 时进 query），-q/--query 强制 query，--json 发送 JSON 请求体，-F 走 multipart（k=@path 上传文件，k=value 普通字段）。\n二进制响应必须用 -o/--output 指定文件；不支持 --format table。",
		Resource:      "api",
		UsageOverride: "nacos-admin api [METHOD] <path> [flags]",
		Examples: []string{
			"nacos-admin api GET /v3/admin/core/namespace/list",
			"nacos-admin api POST /v3/admin/ns/ops/switches -p entry=pushEnabled -p value=true",
			"nacos-admin api POST /v3/admin/cs/config/clone -q namespaceId=public --json @clone.json",
			"nacos-admin api POST /v3/admin/ai/skills/upload -F file=@skill.zip -p overwrite=true",
			"nacos-admin api GET /v3/admin/cs/config/export -p dataId=my-data -p groupName=DEFAULT_GROUP -o config.zip",
		},
		Flags: []FlagDef{
			{Name: "param", Short: "p", Type: "stringArray", Usage: "参数 k=v，可重复；按方法自动路由 query/form"},
			{Name: "query", Short: "q", Type: "stringArray", Usage: "强制作为 query 参数 k=v，可重复"},
			{Name: "json", Type: "string", Usage: "JSON 请求体：内联 JSON、@file.json 或 - 读 stdin"},
			{Name: "file", Short: "F", Type: "stringArray", Usage: "multipart 字段 k=@path 或 k=value，可重复"},
		},
		CustomRun: runAPI,
	}
}

func parseKV(arg string) (string, string, error) {
	k, v, ok := strings.Cut(arg, "=")
	if !ok || k == "" {
		return "", "", apperr.Usage(fmt.Sprintf("invalid parameter %q (expected k=v)", arg), "pass parameters as -p key=value")
	}
	return k, v, nil
}

type apiKV struct {
	key         string
	value       string
	forcedQuery bool
}

// normalizeAPIPath validates and canonicalizes the user supplied path. It
// rejects ambiguous or traversal paths before any URL decoding can change
// which endpoint is reached.
func normalizeAPIPath(raw string) (path string, inlineQuery url.Values, err error) {
	inlineQuery = url.Values{}
	path = raw
	if strings.Contains(path, "#") {
		return "", nil, apperr.Usage(fmt.Sprintf("path %q must not contain a fragment", raw), "pass query parameters with -q/--query or -p/--param")
	}
	if i := strings.IndexByte(path, '?'); i >= 0 {
		q, perr := url.ParseQuery(path[i+1:])
		if perr != nil {
			return "", nil, apperr.Usage(fmt.Sprintf("invalid query string in path: %v", perr), "")
		}
		inlineQuery = q
		path = path[:i]
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	decoded, perr := url.PathUnescape(path)
	if perr != nil {
		return "", nil, apperr.Usage(fmt.Sprintf("invalid percent-encoding in path %q", raw), "pass a plain /v3/admin/* path")
	}
	if strings.ContainsAny(decoded, "\\") || strings.ContainsAny(decoded, "\x00\r\n") {
		return "", nil, apperr.Usage(fmt.Sprintf("path %q contains characters that are not allowed", raw), "pass a plain /v3/admin/* path")
	}
	for _, seg := range strings.Split(decoded, "/") {
		if seg == "." || seg == ".." {
			return "", nil, apperr.Usage(fmt.Sprintf("path %q contains dot segments", raw), "only plain /v3/admin/* paths are allowed")
		}
	}
	cleaned := stdpath.Clean(decoded)
	if cleaned != strings.TrimRight(decoded, "/") && cleaned != decoded {
		return "", nil, apperr.Usage(fmt.Sprintf("path %q is not a canonical /v3/admin/* path", raw), "avoid empty or ambiguous path segments")
	}
	if strings.HasPrefix(cleaned, "/nacos/v3/admin") {
		cleaned = strings.TrimPrefix(cleaned, "/nacos")
	}
	if !strings.HasPrefix(cleaned, "/v3/admin/") {
		return "", nil, apperr.Usage(fmt.Sprintf("path %q is outside the allowed /v3/admin/* scope", raw),
			"only /v3/admin/* paths are allowed (a leading /nacos prefix is tolerated)")
	}
	return cleaned, inlineQuery, nil
}

// orderedAPIParams scans the raw argument list so -p and -q keep their
// relative order even when interleaved.
func (st *runState) orderedAPIParams() ([]apiKV, error) {
	args := st.rawArgs
	var out []apiKV
	for i := 0; i < len(args); i++ {
		a := args[i]
		kind := ""
		val := ""
		hasVal := false
		switch {
		case a == "-p" || a == "--param":
			kind = "p"
			if i+1 < len(args) {
				val = args[i+1]
				hasVal = true
				i++
			}
		case strings.HasPrefix(a, "--param="):
			kind, val, hasVal = "p", strings.TrimPrefix(a, "--param="), true
		case strings.HasPrefix(a, "-p") && !strings.HasPrefix(a, "--") && len(a) > 2:
			kind, val, hasVal = "p", a[2:], true
		case a == "-q" || a == "--query":
			kind = "q"
			if i+1 < len(args) {
				val = args[i+1]
				hasVal = true
				i++
			}
		case strings.HasPrefix(a, "--query="):
			kind, val, hasVal = "q", strings.TrimPrefix(a, "--query="), true
		case strings.HasPrefix(a, "-q") && !strings.HasPrefix(a, "--") && len(a) > 2:
			kind, val, hasVal = "q", a[2:], true
		}
		if kind == "" || !hasVal {
			continue
		}
		k, v, err := parseKV(val)
		if err != nil {
			return nil, err
		}
		out = append(out, apiKV{key: k, value: v, forcedQuery: kind == "q"})
	}
	return out, nil
}

func validateAPIOperation(op *spec.Operation, req *client.Request, jsonSet, fileSet bool) error {
	if op == nil {
		return nil
	}
	present := map[string]bool{}
	for k := range req.Query {
		present[k] = true
	}
	for k := range req.Form {
		present[k] = true
	}
	for k := range req.MultipartFields {
		present[k] = true
	}
	for _, f := range req.Files {
		present[f.Field] = true
	}
	for _, p := range op.Params {
		if !p.Required || p.In == "path" {
			continue
		}
		if !present[p.Name] {
			return apperr.Usage(fmt.Sprintf("missing required parameter %q for %s %s", p.Name, op.Method, op.Path),
				fmt.Sprintf("pass -p %s=<value> (or -q %s=<value>)", p.Name, p.Name))
		}
	}
	if op.HasJSONBody && !jsonSet {
		return apperr.Usage(fmt.Sprintf("%s %s requires a JSON request body", op.Method, op.Path),
			"pass --json '<json>', --json @file.json or --json -")
	}
	if op.HasMultipart && !fileSet {
		return apperr.Usage(fmt.Sprintf("%s %s requires multipart form data", op.Method, op.Path),
			"pass -F file=@path (repeatable; use -F key=value for plain fields)")
	}
	return nil
}

func runAPI(rc *runContext) error {
	st := rc.st
	cmd := rc.cmd
	args := rc.args

	method := "GET"
	var rawPath string
	switch len(args) {
	case 1:
		rawPath = args[0]
	case 2:
		method = strings.ToUpper(args[0])
		rawPath = args[1]
	default:
		return apperr.Usage("api expects [METHOD] <path>", "usage: nacos-admin api [METHOD] /v3/admin/... [flags]")
	}
	switch method {
	case "GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS":
	default:
		return apperr.Usage(fmt.Sprintf("unsupported HTTP method %q", method), "use GET, POST, PUT, DELETE, PATCH, HEAD or OPTIONS")
	}

	path, inlineQuery, err := normalizeAPIPath(rawPath)
	if err != nil {
		return err
	}

	fileArgs, _ := cmd.Flags().GetStringArray("file")
	jsonArg, _ := cmd.Flags().GetString("json")
	jsonSet := cmd.Flags().Changed("json")
	fileSet := cmd.Flags().Changed("file")
	if jsonSet && fileSet {
		return apperr.Usage("--json cannot be combined with -F/--file", "send either a JSON body or multipart form data")
	}
	ordered, err := st.orderedAPIParams()
	if err != nil {
		return err
	}
	query := url.Values{}
	for k, vals := range inlineQuery {
		for _, v := range vals {
			query.Add(k, v)
		}
	}
	form := url.Values{}
	routeForm := (method == "POST" || method == "PUT" || method == "PATCH") && !jsonSet && !fileSet
	for _, kv := range ordered {
		if kv.forcedQuery || !routeForm {
			query.Add(kv.key, kv.value)
		} else {
			form.Add(kv.key, kv.value)
		}
	}
	var files []client.FilePart
	multipartFields := url.Values{}
	for _, f := range fileArgs {
		k, v, err := parseKV(f)
		if err != nil {
			return err
		}
		if strings.HasPrefix(v, "@") {
			files = append(files, client.FilePart{Field: k, Path: strings.TrimPrefix(v, "@")})
		} else {
			multipartFields.Add(k, v)
		}
	}
	var jsonBody []byte
	if jsonSet {
		body, err := st.readJSONArg(jsonArg, "--json")
		if err != nil {
			return err
		}
		jsonBody = body
	}

	outOpt, err := st.outputOptions(false)
	if err != nil {
		return err
	}
	res, err := st.resolve()
	if err != nil {
		return err
	}
	// Tolerate paths that include the configured server context path.
	if u, err := url.Parse(res.Server); err == nil && u.Path != "" && u.Path != "/" {
		ctx := strings.TrimRight(u.Path, "/")
		if ctx != "/nacos" && strings.HasPrefix(path, ctx+"/v3/admin") {
			path = strings.TrimPrefix(path, ctx)
		}
	}
	req := client.Request{
		Method:          method,
		Path:            path,
		Query:           query,
		Form:            form,
		JSONBody:        jsonBody,
		Files:           files,
		MultipartFields: multipartFields,
		OutputPath:      st.flagOutput,
	}
	op := spec.ByMethodPath(method, path)
	if err := validateAPIOperation(op, &req, jsonSet, fileSet); err != nil {
		return err
	}
	if op != nil && op.HasBinary && st.flagOutput == "" && !st.flagDryRun {
		return apperr.Usage("binary response requires -o/--output <file>", "re-run with -o <file> to save the downloaded content")
	}
	cl := st.client(res)
	if st.flagDryRun {
		prev := cl.Preview(req)
		b, err := marshalJSON(prev)
		if err != nil {
			return apperr.Internal(fmt.Sprintf("encode dry-run request: %v", err))
		}
		return RenderData(st.app.Stdout, b, previewOutputOptions(outOpt))
	}
	for i := range req.Files {
		p := st.app.resolvePath(req.Files[i].Path)
		if _, err := os.Stat(p); err != nil {
			return apperr.Usage(fmt.Sprintf("file not found: %s", req.Files[i].Path), "pass k=@path to an existing file")
		}
		req.Files[i].Path = p
	}
	resp, err := cl.Do(context.Background(), req)
	if err != nil {
		return err
	}
	return st.renderResponse(resp, outOpt)
}
