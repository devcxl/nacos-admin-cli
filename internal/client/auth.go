package client

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/devcxl/nacos-admin-cli/internal/apperr"
)

type tokenEntry struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expiresAt"` // unix seconds
}

func (c *Client) authHeaders(ctx context.Context, req *Request, force bool) (map[string]string, error) {
	if req.Anonymous {
		return nil, nil
	}
	switch c.opt.Auth.Type {
	case "", "none":
		return nil, nil
	case "token":
		if c.opt.Auth.Token == "" {
			return nil, apperr.Usage("auth.token is required for auth.type token", "set auth.token in the profile or NACOS_ADMIN_TOKEN")
		}
		return map[string]string{"accessToken": c.opt.Auth.Token}, nil
	case "nacos", "oidc":
		tok, err := c.token(ctx, force)
		if err != nil {
			return nil, err
		}
		return map[string]string{"accessToken": tok}, nil
	case "aliyun":
		if c.opt.Auth.AccessKey == "" || c.opt.Auth.SecretKey == "" {
			return nil, apperr.Usage("auth.accessKey and auth.secretKey are required for auth.type aliyun",
				"set auth.accessKey/secretKey in the profile or NACOS_ADMIN_ACCESS_KEY/NACOS_ADMIN_SECRET_KEY")
		}
		// POST/PUT params live in the form body; merge both locations so
		// signing sees namespaceId/groupName wherever they were routed.
		merged := url.Values{}
		for k, vals := range req.Form {
			merged[k] = append(merged[k], vals...)
		}
		for k, vals := range req.Query {
			merged[k] = append([]string(nil), vals...)
		}
		tenant, group := SpasSignTarget(req.Path, merged, c.opt.Namespace)
		return SpasHeaders(c.opt.Auth.AccessKey, c.opt.Auth.SecretKey, c.opt.Auth.SecurityToken, tenant, group, c.now().UnixMilli()), nil
	default:
		return nil, apperr.Usage(fmt.Sprintf("unknown auth.type %q", c.opt.Auth.Type), "allowed: none, nacos, aliyun, token, oidc")
	}
}

func (c *Client) token(ctx context.Context, force bool) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch c.opt.Auth.Type {
	case "nacos":
		return c.nacosToken(ctx, force)
	case "oidc":
		return c.oidcToken(ctx, force)
	default:
		return "", apperr.Internal("token requested for auth type " + c.opt.Auth.Type)
	}
}

func (c *Client) cacheIdentity() string {
	a := c.opt.Auth
	switch a.Type {
	case "nacos":
		return "nacos|" + a.Username
	case "oidc":
		return "oidc|" + a.Issuer + "|" + a.TokenEndpoint + "|" + a.ClientID + "|" + a.Scope
	default:
		return a.Type
	}
}

func (c *Client) cachePath() string {
	if c.opt.CacheDir == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(c.opt.ProfileName + "\x00" + c.opt.Server + "\x00" + c.cacheIdentity()))
	return filepath.Join(c.opt.CacheDir, hex.EncodeToString(sum[:])+".json")
}

func (c *Client) loadCachedToken() (string, int64, bool) {
	path := c.cachePath()
	if path == "" {
		return "", 0, false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", 0, false
	}
	var e tokenEntry
	if err := json.Unmarshal(raw, &e); err != nil || e.Token == "" {
		return "", 0, false
	}
	return e.Token, e.ExpiresAt, true
}

func (c *Client) saveCachedToken(token string, expiresAt int64) {
	path := c.cachePath()
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		c.verbosef("token cache: mkdir %s: %v", filepath.Dir(path), err)
		return
	}
	raw, _ := json.Marshal(tokenEntry{Token: token, ExpiresAt: expiresAt})
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".token-*")
	if err != nil {
		c.verbosef("token cache: create temp in %s: %v", dir, err)
		return
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(raw); err != nil {
		c.verbosef("token cache: write %s: %v", path, err)
		return
	}
	if err := f.Chmod(0o600); err != nil {
		c.verbosef("token cache: chmod %s: %v", path, err)
		return
	}
	if err := f.Close(); err != nil {
		c.verbosef("token cache: close %s: %v", path, err)
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		c.verbosef("token cache: rename %s: %v", path, err)
		return
	}
	ok = true
}

func (c *Client) addSecret(s string) {
	if s != "" && c.opt.AddSecret != nil {
		c.opt.AddSecret(s)
	}
}

// nacosToken returns a Nacos accessToken, logging in when needed.
// Cached tokens are refreshed when less than 60 seconds remain.
func (c *Client) nacosToken(ctx context.Context, force bool) (string, error) {
	if c.opt.Auth.Username == "" || c.opt.Auth.Password == "" {
		return "", apperr.Usage("auth.username and auth.password are required for auth.type nacos",
			"set them in the profile, NACOS_ADMIN_USERNAME/NACOS_ADMIN_PASSWORD, or --username/--password-stdin")
	}
	now := c.now().Unix()
	if !force {
		if tok, exp, ok := c.loadCachedToken(); ok && exp-now > 60 {
			c.addSecret(tok)
			return tok, nil
		}
	}
	form := url.Values{}
	form.Set("username", c.opt.Auth.Username)
	form.Set("password", c.opt.Auth.Password)
	c.verbosef("login: POST %s/v3/auth/user/login", c.opt.Server)
	raw, err := c.execute(ctx, &Request{Method: http.MethodPost, Path: "/v3/auth/user/login", Form: form}, nil)
	if err != nil {
		return "", err
	}
	if raw.StatusCode < 200 || raw.StatusCode >= 300 {
		return "", loginError(raw, "nacos")
	}
	var resp struct {
		AccessToken string  `json:"accessToken"`
		TokenTTL    float64 `json:"tokenTtl"`
	}
	if err := json.Unmarshal(raw.Body, &resp); err != nil || resp.AccessToken == "" {
		if env := parseEnvelope(raw.Body); env != nil {
			return "", c.envelopeError(raw.StatusCode, env)
		}
		msg := strings.TrimSpace(string(raw.Body))
		if msg == "" {
			msg = "login response did not contain accessToken"
		}
		return "", apperr.Auth("login failed: "+msg, "check username/password and the server auth plugin")
	}
	ttl := resp.TokenTTL
	if ttl <= 0 {
		ttl = 3600
	}
	expiresAt := now + int64(ttl)
	c.saveCachedToken(resp.AccessToken, expiresAt)
	c.addSecret(resp.AccessToken)
	c.verbosef("login: obtained nacos accessToken (ttl=%ds)", int64(ttl))
	return resp.AccessToken, nil
}

func loginError(raw *rawResponse, kind string) error {
	if env := parseEnvelope(raw.Body); env != nil {
		if *env.Code == 23000 {
			e := apperr.Auth(env.Message, "the server auth plugin is not nacos/ldap; use auth.type oidc or token")
			e.HTTPStatus = raw.StatusCode
			e.NacosCode = env.Code
			return e
		}
		e := apperr.Auth(nonEmpty(env.Message, "login failed"), "check username/password and the server auth plugin")
		e.HTTPStatus = raw.StatusCode
		e.NacosCode = env.Code
		return e
	}
	msg := strings.TrimSpace(string(raw.Body))
	if len(msg) > 300 {
		msg = msg[:300] + "..."
	}
	if msg == "" {
		msg = fmt.Sprintf("login failed (HTTP %d)", raw.StatusCode)
	}
	e := apperr.Auth(msg, "check username/password; verify auth.type matches the server's auth plugin")
	e.HTTPStatus = raw.StatusCode
	return e
}

func nonEmpty(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

// oidcToken obtains (and caches) a token via the OAuth2 client credentials flow.
// Tokens are refreshed once about 90% of their lifetime has elapsed.
func (c *Client) oidcToken(ctx context.Context, force bool) (string, error) {
	a := c.opt.Auth
	if a.ClientID == "" || a.ClientSecret == "" {
		return "", apperr.Usage("auth.clientId and auth.clientSecret are required for auth.type oidc",
			"set them in the profile or NACOS_ADMIN_OIDC_CLIENT_ID/NACOS_ADMIN_OIDC_CLIENT_SECRET")
	}
	if a.Issuer == "" && a.TokenEndpoint == "" {
		return "", apperr.Usage("auth.issuer or auth.tokenEndpoint is required for auth.type oidc",
			"set auth.issuer (or auth.tokenEndpoint) in the profile or NACOS_ADMIN_OIDC_ISSUER")
	}
	now := c.now().Unix()
	if !force {
		if tok, exp, ok := c.loadCachedToken(); ok && exp > now {
			c.addSecret(tok)
			return tok, nil
		}
	}
	endpoint, err := c.oidcTokenEndpoint(ctx)
	if err != nil {
		return "", err
	}
	scope := a.Scope
	if scope == "" {
		scope = "openid"
	}
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", a.ClientID)
	form.Set("client_secret", a.ClientSecret)
	form.Set("scope", scope)
	c.verbosef("oidc: POST %s (grant_type=client_credentials)", endpoint)
	raw, err := c.doAbsolute(ctx, http.MethodPost, endpoint, form)
	if err != nil {
		return "", err
	}
	if raw.StatusCode < 200 || raw.StatusCode >= 300 {
		msg := oidcErrorText(raw.Body)
		e := apperr.Auth(fmt.Sprintf("oidc token request failed (HTTP %d): %s", raw.StatusCode, msg),
			"check auth.issuer/tokenEndpoint, clientId, clientSecret and scope")
		e.HTTPStatus = raw.StatusCode
		return "", e
	}
	tok, ttl, err := parseOIDCToken(raw.Body)
	if err != nil {
		return "", apperr.Auth("oidc token response invalid: "+err.Error(), "check the IdP token endpoint")
	}
	if ttl <= 0 {
		ttl = 300 * time.Second
	}
	refreshAt := now + int64(ttl.Seconds()*0.9)
	if refreshAt <= now {
		refreshAt = now + 1
	}
	c.saveCachedToken(tok, refreshAt)
	c.addSecret(tok)
	c.verbosef("oidc: obtained access_token (expires_in=%s)", ttl)
	return tok, nil
}

func (c *Client) oidcTokenEndpoint(ctx context.Context) (string, error) {
	a := c.opt.Auth
	if a.TokenEndpoint != "" {
		if err := validateTokenEndpoint(a.TokenEndpoint, a.Issuer); err != nil {
			return "", err
		}
		return a.TokenEndpoint, nil
	}
	if c.oidcEndpoint != "" {
		return c.oidcEndpoint, nil
	}
	discovery := strings.TrimRight(a.Issuer, "/") + "/.well-known/openid-configuration"
	raw, err := c.doAbsolute(ctx, http.MethodGet, discovery, nil)
	if err != nil {
		return "", err
	}
	if raw.StatusCode < 200 || raw.StatusCode >= 300 {
		e := apperr.Auth(fmt.Sprintf("oidc discovery failed (HTTP %d): %s", raw.StatusCode, oidcErrorText(raw.Body)),
			"check auth.issuer or set auth.tokenEndpoint explicitly")
		e.HTTPStatus = raw.StatusCode
		return "", e
	}
	var doc struct {
		Issuer        string `json:"issuer"`
		TokenEndpoint string `json:"token_endpoint"`
	}
	if err := json.Unmarshal(raw.Body, &doc); err != nil || doc.TokenEndpoint == "" {
		return "", apperr.Auth("oidc discovery document has no token_endpoint", "set auth.tokenEndpoint explicitly in the profile")
	}
	if doc.Issuer != "" && strings.TrimRight(doc.Issuer, "/") != strings.TrimRight(a.Issuer, "/") {
		return "", apperr.Auth(fmt.Sprintf("oidc discovery issuer mismatch: got %q, want %q", doc.Issuer, a.Issuer),
			"check auth.issuer or set auth.tokenEndpoint explicitly")
	}
	if err := validateTokenEndpoint(doc.TokenEndpoint, a.Issuer); err != nil {
		return "", err
	}
	c.oidcEndpoint = doc.TokenEndpoint
	return doc.TokenEndpoint, nil
}

// validateTokenEndpoint ensures discovery cannot redirect client credentials
// to a non-HTTP endpoint or downgrade HTTPS to plain HTTP (loopback test IdPs
// are exempt).
func validateTokenEndpoint(endpoint, issuer string) error {
	u, err := url.Parse(endpoint)
	if err != nil || !u.IsAbs() || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return apperr.Auth(fmt.Sprintf("invalid oidc token endpoint %q", endpoint), "token endpoint must be an absolute http(s) URL")
	}
	if issuer != "" {
		if iu, err := url.Parse(issuer); err == nil && iu.Scheme == "https" && u.Scheme != "https" && !isLoopbackHost(u.Hostname()) {
			return apperr.Auth(fmt.Sprintf("refusing to send oidc client credentials over plain HTTP to %s", u.Host),
				"use an https token endpoint or set auth.tokenEndpoint to a trusted HTTPS URL")
		}
	}
	return nil
}

func isLoopbackHost(host string) bool {
	return host == "localhost" || host == "::1" || host == "127.0.0.1" || strings.HasPrefix(host, "127.")
}

func parseOIDCToken(body []byte) (string, time.Duration, error) {
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return "", 0, err
	}
	tok, _ := m["access_token"].(string)
	if tok == "" {
		return "", 0, fmt.Errorf("missing access_token")
	}
	ttl := 0.0
	switch v := m["expires_in"].(type) {
	case json.Number:
		f, err := v.Float64()
		if err == nil {
			ttl = f
		}
	case string:
		var f float64
		if _, err := fmt.Sscanf(v, "%f", &f); err == nil {
			ttl = f
		}
	}
	var d time.Duration
	if ttl > 0 {
		d = time.Duration(ttl * float64(time.Second))
	}
	return tok, d, nil
}

func oidcErrorText(body []byte) string {
	var m map[string]any
	if err := json.Unmarshal(body, &m); err == nil {
		if d, ok := m["error_description"].(string); ok && d != "" {
			return d
		}
		if e, ok := m["error"].(string); ok && e != "" {
			return e
		}
		if msg, ok := m["message"].(string); ok && msg != "" {
			return msg
		}
	}
	msg := strings.TrimSpace(string(body))
	if len(msg) > 300 {
		msg = msg[:300] + "..."
	}
	if msg == "" {
		msg = "empty response"
	}
	return msg
}

// doAbsolute performs a request against an absolute URL (OIDC IdP endpoints)
// without Nacos authentication headers.
func (c *Client) doAbsolute(ctx context.Context, method, absURL string, form url.Values) (*rawResponse, error) {
	r := c.http.R().SetContext(ctx).SetDoNotParseResponse(true)
	r.SetHeader("User-Agent", "nacos-admin/"+c.opt.Version)
	if form != nil {
		r.SetFormDataFromValues(form)
	}
	c.verbosef("> %s %s", method, absURL)
	resp, err := r.Execute(method, absURL)
	if err != nil {
		return nil, networkError(err)
	}
	rc := resp.RawBody()
	data, readErr := io.ReadAll(rc)
	_ = rc.Close()
	if readErr != nil {
		return nil, networkError(readErr)
	}
	c.verbosef("< %d (%d bytes)", resp.StatusCode(), len(data))
	return &rawResponse{StatusCode: resp.StatusCode(), Header: resp.Header(), Body: data}, nil
}
