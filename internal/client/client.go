// Package client implements the Nacos 3.x Admin API transport: request
// encoding, the five authentication modes, token caching, response unwrapping
// and error classification.
package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"

	"github.com/devcxl/nacos-admin-cli/internal/apperr"
	"github.com/devcxl/nacos-admin-cli/internal/config"
)

// Options configures a Client.
type Options struct {
	Server      string // normalized base URL including context path
	Namespace   string
	Timeout     time.Duration
	Auth        config.Auth
	CacheDir    string
	ProfileName string
	Version     string
	Verbose     bool
	Logf        func(format string, args ...any)
	Transport   http.RoundTripper
	Now         func() time.Time
	AddSecret   func(string) // registers dynamic credentials for redaction
}

// FilePart is one file in a multipart request.
type FilePart struct {
	Field string
	Path  string
}

// Request describes one API call.
type Request struct {
	Method          string
	Path            string // /v3/admin/...
	Query           url.Values
	Form            url.Values // application/x-www-form-urlencoded body
	JSONBody        []byte     // application/json body
	Files           []FilePart
	MultipartFields url.Values // plain fields sent with multipart
	OutputPath      string     // write raw response body to this file
	Anonymous       bool       // skip authentication (public endpoints)
	Binary          bool       // endpoint is known to return binary data
}

// Response is the result of a successful call.
type Response struct {
	StatusCode int
	Header     http.Header
	Data       json.RawMessage // unwrapped data (or whole JSON body when not an envelope)
	NonJSON    bool            // body was not JSON; Raw holds the text
	Raw        []byte
	SavedPath  string
}

// Client talks to one Nacos server.
type Client struct {
	opt  Options
	http *resty.Client
	now  func() time.Time

	mu           sync.Mutex
	tokenCache   map[string]string // in-memory fallback/current tokens
	oidcEndpoint string
}

// New creates a Client.
func New(opt Options) *Client {
	if opt.Now == nil {
		opt.Now = time.Now
	}
	if opt.Timeout <= 0 {
		opt.Timeout = 30 * time.Second
	}
	if opt.Version == "" {
		opt.Version = "dev"
	}
	hc := &http.Client{
		Timeout: opt.Timeout,
		// Never follow redirects: forwarding accessToken/Spas-* headers to a
		// different origin (or escaping the /v3/admin scope) must not happen.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	if opt.Transport != nil {
		hc.Transport = opt.Transport
	}
	r := resty.NewWithClient(hc)
	r.SetDoNotParseResponse(true)
	r.SetAllowGetMethodPayload(true)
	return &Client{
		opt:        opt,
		http:       r,
		now:        opt.Now,
		tokenCache: map[string]string{},
	}
}

func (c *Client) verbosef(format string, args ...any) {
	if c.opt.Verbose && c.opt.Logf != nil {
		c.opt.Logf(format, args...)
	}
}

// Preview builds the redacted structured request object used by --dry-run.
func (c *Client) Preview(req Request) map[string]any {
	method := strings.ToUpper(req.Method)
	if method == "" {
		method = http.MethodGet
	}
	secrets := c.knownSecrets()
	redactedQuery := redactValues(req.Query, secrets)
	query := queryObject(redactedQuery)
	u := c.opt.Server + req.Path
	if enc := redactedQuery.Encode(); enc != "" {
		u += "?" + enc
	}
	headers := map[string]any{}
	switch {
	case req.Anonymous:
	case c.opt.Auth.Type == "nacos", c.opt.Auth.Type == "oidc", c.opt.Auth.Type == "token":
		headers["accessToken"] = "***"
	case c.opt.Auth.Type == "aliyun":
		headers["Spas-AccessKey"] = "***"
		headers["Spas-Signature"] = "***"
		headers["timeStamp"] = fmt.Sprintf("%d", c.now().UnixMilli())
		if c.opt.Auth.SecurityToken != "" {
			headers["Spas-SecurityToken"] = "***"
		}
	}
	var body any
	switch {
	case len(req.JSONBody) > 0:
		headers["Content-Type"] = "application/json"
		body = redactJSONBytes(req.JSONBody, secrets)
	case len(req.Files) > 0 || len(req.MultipartFields) > 0:
		headers["Content-Type"] = "multipart/form-data"
		m := map[string]any{}
		for k, vals := range req.MultipartFields {
			if isSensitiveKey(k) {
				m[k] = "***"
				continue
			}
			m[k] = redactAny(valuesOrSingle(vals), secrets)
		}
		for _, f := range req.Files {
			m[f.Field] = appendAny(m[f.Field], "@"+f.Path)
		}
		body = m
	case len(req.Form) > 0:
		headers["Content-Type"] = "application/x-www-form-urlencoded"
		body = queryObject(redactValues(req.Form, secrets))
	}
	return map[string]any{
		"method":  method,
		"url":     u,
		"query":   query,
		"headers": headers,
		"body":    body,
	}
}

func appendAny(existing any, val any) any {
	switch t := existing.(type) {
	case nil:
		return val
	case []any:
		return append(t, val)
	default:
		return []any{t, val}
	}
}

func (c *Client) knownSecrets() []string {
	a := c.opt.Auth
	var out []string
	for _, s := range []string{a.Password, a.AccessKey, a.SecretKey, a.SecurityToken, a.Token, a.ClientSecret} {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

var sensitiveKeyParts = []string{
	"password", "passwd", "secret", "token", "credential", "authorization",
	"accesskey", "privatekey", "signature", "cookie", "session",
}

func isSensitiveKey(k string) bool {
	lk := strings.ToLower(k)
	for _, part := range sensitiveKeyParts {
		if strings.Contains(lk, part) {
			return true
		}
	}
	return false
}

func redactString(v string, secrets []string) string {
	for _, sec := range secrets {
		if sec != "" {
			v = strings.ReplaceAll(v, sec, "***")
		}
	}
	trimmed := strings.TrimSpace(v)
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		if json.Valid([]byte(trimmed)) {
			red := redactJSONBytes([]byte(trimmed), secrets)
			if b, err := json.Marshal(red); err == nil {
				return string(b)
			}
		}
	}
	return v
}

func redactJSONBytes(raw []byte, secrets []string) any {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return string(raw)
	}
	return redactAny(v, secrets)
}

func redactAny(v any, secrets []string) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if isSensitiveKey(k) {
				out[k] = "***"
				continue
			}
			out[k] = redactAny(val, secrets)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = redactAny(val, secrets)
		}
		return out
	case string:
		return redactString(t, secrets)
	default:
		return v
	}
}

func redactValues(v url.Values, secrets []string) url.Values {
	out := url.Values{}
	for k, vals := range v {
		if isSensitiveKey(k) {
			out[k] = []string{"***"}
			continue
		}
		for _, val := range vals {
			out[k] = append(out[k], redactString(val, secrets))
		}
	}
	return out
}

func valuesOrSingle(vals []string) any {
	if len(vals) == 1 {
		return vals[0]
	}
	return append([]string(nil), vals...)
}

func queryObject(v url.Values) map[string]any {
	out := map[string]any{}
	for k, vals := range v {
		out[k] = valuesOrSingle(vals)
	}
	return out
}

type rawResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// Do executes a request and returns the unwrapped response.
func (c *Client) Do(ctx context.Context, req Request) (*Response, error) {
	method := strings.ToUpper(req.Method)
	if method == "" {
		method = http.MethodGet
	}
	req.Method = method
	if req.Query == nil {
		req.Query = url.Values{}
	}
	if req.Form == nil {
		req.Form = url.Values{}
	}

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		headers, err := c.authHeaders(ctx, &req, attempt > 0)
		if err != nil {
			return nil, err
		}
		raw, err := c.execute(ctx, &req, headers)
		if err != nil {
			return nil, err
		}
		if attempt == 0 && raw.StatusCode == http.StatusForbidden && c.refreshable() {
			if env := parseEnvelope(raw.Body); env != nil && env.Code != nil && *env.Code == 10001 {
				c.verbosef("403 with code 10001; refreshing token and retrying once")
				lastErr = nil
				continue
			}
		}
		return c.finish(&req, raw)
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, apperr.Auth("authentication failed", c.authHint(0))
}

func (c *Client) refreshable() bool {
	return c.opt.Auth.Type == "nacos" || c.opt.Auth.Type == "oidc"
}

func (c *Client) execute(ctx context.Context, req *Request, headers map[string]string) (*rawResponse, error) {
	r := c.http.R().SetContext(ctx).SetDoNotParseResponse(true)
	r.SetHeader("User-Agent", "nacos-admin/"+c.opt.Version)
	for k, v := range headers {
		r.SetHeader(k, v)
	}
	if len(req.Query) > 0 {
		r.SetQueryParamsFromValues(req.Query)
	}
	switch {
	case len(req.Files) > 0 || len(req.MultipartFields) > 0:
		for _, f := range req.Files {
			r.SetFile(f.Field, f.Path)
		}
		for k, vals := range req.MultipartFields {
			for _, v := range vals {
				r.SetMultipartField(k, "", "", strings.NewReader(v))
			}
		}
	case len(req.JSONBody) > 0:
		r.SetHeader("Content-Type", "application/json")
		r.SetBody(req.JSONBody)
	case len(req.Form) > 0:
		r.SetFormDataFromValues(req.Form)
	}
	fullURL := c.opt.Server + req.Path
	if enc := redactValues(req.Query, c.knownSecrets()).Encode(); enc != "" {
		fullURL += "?" + enc
	}
	c.verbosef("> %s %s", req.Method, fullURL)
	start := c.now()
	resp, err := r.Execute(req.Method, c.opt.Server+req.Path)
	if err != nil {
		return nil, networkError(err)
	}
	body, readErr := io.ReadAll(resp.RawBody())
	_ = resp.RawBody().Close()
	if readErr != nil {
		return nil, networkError(readErr)
	}
	c.verbosef("< %d (%d bytes, %s)", resp.StatusCode(), len(body), time.Since(start).Round(time.Millisecond))
	return &rawResponse{StatusCode: resp.StatusCode(), Header: resp.Header(), Body: body}, nil
}

func networkError(err error) *apperr.Error {
	msg := err.Error()
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		msg = "request timed out: " + msg
	} else if errors.Is(err, context.DeadlineExceeded) {
		msg = "request timed out"
	}
	return apperr.Network(msg, "check --server, DNS resolution and network connectivity")
}

type envelope struct {
	Code    *int            `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func parseEnvelope(body []byte) *envelope {
	trimmed := strings.TrimSpace(string(body))
	if !strings.HasPrefix(trimmed, "{") {
		return nil
	}
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil
	}
	if env.Code == nil {
		return nil
	}
	return &env
}

func isJSONContentType(ct string) bool {
	ct = strings.ToLower(ct)
	return strings.Contains(ct, "application/json") || strings.Contains(ct, "+json")
}

func looksLikeJSON(body []byte) bool {
	t := strings.TrimSpace(string(body))
	if t == "" {
		return false
	}
	if t[0] != '{' && t[0] != '[' {
		return false
	}
	return json.Valid([]byte(t))
}

func isBinaryContentType(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(ct))
	if ct == "" {
		return false
	}
	if strings.HasPrefix(ct, "text/") || strings.Contains(ct, "json") || strings.Contains(ct, "xml") ||
		strings.Contains(ct, "javascript") || strings.Contains(ct, "x-www-form-urlencoded") ||
		strings.Contains(ct, "yaml") || strings.Contains(ct, "csv") {
		return false
	}
	return true
}

func (c *Client) finish(req *Request, raw *rawResponse) (*Response, error) {
	ct := raw.Header.Get("Content-Type")
	jsonBody := isJSONContentType(ct) || looksLikeJSON(raw.Body)
	if raw.StatusCode < 200 || raw.StatusCode >= 300 {
		return nil, c.httpError(raw, jsonBody)
	}
	if req.OutputPath != "" {
		if env := parseEnvelope(raw.Body); env != nil && *env.Code != 0 {
			return nil, c.envelopeError(raw.StatusCode, env)
		}
		if err := writeOutput(req.OutputPath, raw.Body); err != nil {
			return nil, apperr.Internal(fmt.Sprintf("write %s: %v", req.OutputPath, err))
		}
		return &Response{StatusCode: raw.StatusCode, Header: raw.Header, SavedPath: req.OutputPath, Raw: raw.Body}, nil
	}
	if req.Binary || isBinaryContentType(ct) {
		return nil, apperr.Usage("binary response requires -o/--output <file>", "re-run with -o <file> to save the downloaded content")
	}
	resp := &Response{StatusCode: raw.StatusCode, Header: raw.Header, Raw: raw.Body}
	if env := parseEnvelope(raw.Body); env != nil {
		if *env.Code != 0 {
			return nil, c.envelopeError(raw.StatusCode, env)
		}
		if len(env.Data) == 0 {
			resp.Data = json.RawMessage("null")
		} else {
			resp.Data = env.Data
		}
		return resp, nil
	}
	if jsonBody {
		resp.Data = json.RawMessage(raw.Body)
		return resp, nil
	}
	resp.NonJSON = true
	return resp, nil
}

// writeOutput writes data atomically with 0600 permissions so exports that
// may contain secrets are not world-readable and a failed write never
// truncates an existing file.
func writeOutput(path string, data []byte) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".nacos-admin-out-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	fail := func(e error) error {
		_ = f.Close()
		_ = os.Remove(tmp)
		return e
	}
	if _, err := f.Write(data); err != nil {
		return fail(err)
	}
	if err := f.Chmod(0o600); err != nil {
		return fail(err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func (c *Client) httpError(raw *rawResponse, jsonBody bool) error {
	if jsonBody {
		if env := parseEnvelope(raw.Body); env != nil {
			return c.envelopeError(raw.StatusCode, env)
		}
	}
	msg := strings.TrimSpace(string(raw.Body))
	if len(msg) > 500 {
		msg = msg[:500] + "..."
	}
	status := raw.StatusCode
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		if msg == "" {
			msg = fmt.Sprintf("authentication failed (HTTP %d)", status)
		}
		e := apperr.Auth(msg, c.authHint(0))
		e.HTTPStatus = status
		return e
	}
	if msg == "" {
		msg = fmt.Sprintf("server returned HTTP %d %s", status, http.StatusText(status))
	}
	e := apperr.Business(msg, "")
	e.HTTPStatus = status
	return e
}

func (c *Client) envelopeError(status int, env *envelope) error {
	code := env.Code
	msg := strings.TrimSpace(env.Message)
	if msg == "" {
		msg = fmt.Sprintf("server returned code %d", *code)
	}
	if detail := envelopeDetail(env.Data); detail != "" && detail != msg {
		msg += ": " + detail
	}
	authStatus := status == http.StatusUnauthorized || status == http.StatusForbidden
	switch {
	case *code == 23000:
		e := apperr.Auth(msg, "the server auth plugin is not nacos/ldap; use auth.type oidc or token")
		e.HTTPStatus = status
		e.NacosCode = code
		return e
	case authStatus || *code == 10001:
		e := apperr.Auth(msg, c.authHint(*code))
		e.HTTPStatus = status
		e.NacosCode = code
		return e
	default:
		e := apperr.Business(msg, "")
		e.HTTPStatus = status
		e.NacosCode = code
		return e
	}
}

func envelopeDetail(data json.RawMessage) string {
	trimmed := strings.TrimSpace(string(data))
	if !strings.HasPrefix(trimmed, "\"") {
		return ""
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return ""
	}
	return strings.TrimSpace(s)
}

func (c *Client) authHint(code int) string {
	switch c.opt.Auth.Type {
	case "none":
		return "the server may have authentication enabled; configure auth.type (nacos, token, oidc or aliyun) in the profile"
	case "token":
		return "the static token may be invalid or expired; update auth.token in the profile"
	case "aliyun":
		return "check auth.accessKey/secretKey and the namespace used for SPAS signing"
	case "nacos":
		if code == 10001 {
			return "check profile/auth type and your permissions for this resource (token was refreshed once)"
		}
		return "check profile/auth type, username/password and your permissions for this resource"
	case "oidc":
		return "check profile/auth type, OIDC client credentials and your permissions for this resource (token was refreshed once)"
	default:
		return "check profile/auth type and credentials"
	}
}
