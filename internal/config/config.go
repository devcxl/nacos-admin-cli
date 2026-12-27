// Package config loads nacos-admin profiles, applies flag/environment
// overrides and normalizes connection settings.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// UsageError marks configuration mistakes caused by the caller (exit code 2).
type UsageError struct{ Msg string }

func (e *UsageError) Error() string { return e.Msg }

// Usagef builds a UsageError.
func Usagef(format string, args ...any) error {
	return &UsageError{Msg: fmt.Sprintf(format, args...)}
}

// IsUsage reports whether err is a configuration usage error.
func IsUsage(err error) bool {
	var ue *UsageError
	return errors.As(err, &ue)
}

// Auth holds credentials for one of the five supported auth types.
type Auth struct {
	Type          string `yaml:"type,omitempty" json:"type,omitempty"`
	Username      string `yaml:"username,omitempty" json:"username,omitempty"`
	Password      string `yaml:"password,omitempty" json:"password,omitempty"`
	AccessKey     string `yaml:"accessKey,omitempty" json:"accessKey,omitempty"`
	SecretKey     string `yaml:"secretKey,omitempty" json:"secretKey,omitempty"`
	SecurityToken string `yaml:"securityToken,omitempty" json:"securityToken,omitempty"`
	Token         string `yaml:"token,omitempty" json:"token,omitempty"`
	Issuer        string `yaml:"issuer,omitempty" json:"issuer,omitempty"`
	TokenEndpoint string `yaml:"tokenEndpoint,omitempty" json:"tokenEndpoint,omitempty"`
	ClientID      string `yaml:"clientId,omitempty" json:"clientId,omitempty"`
	ClientSecret  string `yaml:"clientSecret,omitempty" json:"clientSecret,omitempty"`
	Scope         string `yaml:"scope,omitempty" json:"scope,omitempty"`
}

// Profile is the YAML document stored at ~/.nacos-admin/<name>.yaml.
type Profile struct {
	Server    string `yaml:"server,omitempty" json:"server,omitempty"`
	Namespace string `yaml:"namespace,omitempty" json:"namespace,omitempty"`
	Timeout   string `yaml:"timeout,omitempty" json:"timeout,omitempty"`
	Auth      Auth   `yaml:"auth,omitempty" json:"auth,omitempty"`
}

// Overrides carries values from environment variables or explicit flags.
type Overrides struct {
	Server        string
	Namespace     string
	Timeout       string
	AuthType      string
	Username      string
	Password      string
	AccessKey     string
	SecretKey     string
	SecurityToken string
	Token         string
	Issuer        string
	TokenEndpoint string
	ClientID      string
	ClientSecret  string
	Scope         string
}

// Resolved is the final connection configuration.
type Resolved struct {
	Server      string
	Namespace   string
	Timeout     time.Duration
	Auth        Auth
	ProfileName string
	Warnings    []string
}

// EnvOverrides reads NACOS_ADMIN_* variables.
func EnvOverrides(getenv func(string) string) Overrides {
	if getenv == nil {
		getenv = os.Getenv
	}
	return Overrides{
		Server:        getenv("NACOS_ADMIN_SERVER"),
		Namespace:     getenv("NACOS_ADMIN_NAMESPACE"),
		Timeout:       getenv("NACOS_ADMIN_TIMEOUT"),
		AuthType:      getenv("NACOS_ADMIN_AUTH_TYPE"),
		Username:      getenv("NACOS_ADMIN_USERNAME"),
		Password:      getenv("NACOS_ADMIN_PASSWORD"),
		AccessKey:     getenv("NACOS_ADMIN_ACCESS_KEY"),
		SecretKey:     getenv("NACOS_ADMIN_SECRET_KEY"),
		SecurityToken: getenv("NACOS_ADMIN_SECURITY_TOKEN"),
		Token:         getenv("NACOS_ADMIN_TOKEN"),
		Issuer:        getenv("NACOS_ADMIN_OIDC_ISSUER"),
		TokenEndpoint: getenv("NACOS_ADMIN_OIDC_TOKEN_ENDPOINT"),
		ClientID:      getenv("NACOS_ADMIN_OIDC_CLIENT_ID"),
		ClientSecret:  getenv("NACOS_ADMIN_OIDC_CLIENT_SECRET"),
		Scope:         getenv("NACOS_ADMIN_OIDC_SCOPE"),
	}
}

func pick(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// Resolve merges profile < env < flags and normalizes the result.
func Resolve(profile *Profile, profileName string, env, flags Overrides) (*Resolved, error) {
	if profile == nil {
		profile = &Profile{}
	}
	merged := Overrides{
		Server:        pick(flags.Server, env.Server, profile.Server),
		Namespace:     pick(flags.Namespace, env.Namespace, profile.Namespace),
		Timeout:       pick(flags.Timeout, env.Timeout, profile.Timeout),
		AuthType:      pick(flags.AuthType, env.AuthType, profile.Auth.Type),
		Username:      pick(flags.Username, env.Username, profile.Auth.Username),
		Password:      pick(flags.Password, env.Password, profile.Auth.Password),
		AccessKey:     pick(flags.AccessKey, env.AccessKey, profile.Auth.AccessKey),
		SecretKey:     pick(flags.SecretKey, env.SecretKey, profile.Auth.SecretKey),
		SecurityToken: pick(flags.SecurityToken, env.SecurityToken, profile.Auth.SecurityToken),
		Token:         pick(flags.Token, env.Token, profile.Auth.Token),
		Issuer:        pick(flags.Issuer, env.Issuer, profile.Auth.Issuer),
		TokenEndpoint: pick(flags.TokenEndpoint, env.TokenEndpoint, profile.Auth.TokenEndpoint),
		ClientID:      pick(flags.ClientID, env.ClientID, profile.Auth.ClientID),
		ClientSecret:  pick(flags.ClientSecret, env.ClientSecret, profile.Auth.ClientSecret),
		Scope:         pick(flags.Scope, env.Scope, profile.Auth.Scope),
	}
	if merged.Server == "" {
		return nil, Usagef("no server configured")
	}
	server, err := NormalizeServer(merged.Server)
	if err != nil {
		return nil, err
	}
	ns := merged.Namespace
	if ns == "" {
		ns = "public"
	}
	timeout := 30 * time.Second
	if merged.Timeout != "" {
		d, err := time.ParseDuration(merged.Timeout)
		if err != nil || d <= 0 {
			return nil, Usagef("invalid timeout %q (use a positive duration such as 30s)", merged.Timeout)
		}
		timeout = d
	}
	auth := Auth{
		Type:          strings.ToLower(strings.TrimSpace(merged.AuthType)),
		Username:      merged.Username,
		Password:      merged.Password,
		AccessKey:     merged.AccessKey,
		SecretKey:     merged.SecretKey,
		SecurityToken: merged.SecurityToken,
		Token:         merged.Token,
		Issuer:        merged.Issuer,
		TokenEndpoint: merged.TokenEndpoint,
		ClientID:      merged.ClientID,
		ClientSecret:  merged.ClientSecret,
		Scope:         merged.Scope,
	}
	if auth.Type == "" {
		auth.Type = InferAuthType(auth)
	}
	switch auth.Type {
	case "none", "nacos", "aliyun", "token", "oidc":
	default:
		return nil, Usagef("unknown auth.type %q (allowed: none, nacos, aliyun, token, oidc)", auth.Type)
	}
	return &Resolved{
		Server:      server,
		Namespace:   ns,
		Timeout:     timeout,
		Auth:        auth,
		ProfileName: profileName,
	}, nil
}

// InferAuthType picks an auth type from the populated fields.
func InferAuthType(a Auth) string {
	switch {
	case a.Username != "" || a.Password != "":
		return "nacos"
	case a.AccessKey != "" || a.SecretKey != "":
		return "aliyun"
	case a.Token != "":
		return "token"
	case a.Issuer != "" || a.TokenEndpoint != "" || a.ClientID != "":
		return "oidc"
	default:
		return "none"
	}
}

// NormalizeServer turns a server setting into scheme://host[:port][contextPath].
// Missing scheme defaults to http, missing context path defaults to /nacos.
func NormalizeServer(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", Usagef("no server configured")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", Usagef("invalid server %q: %v", raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", Usagef("invalid server %q: scheme must be http or https", raw)
	}
	if u.Host == "" {
		return "", Usagef("invalid server %q: missing host", raw)
	}
	path := strings.TrimRight(u.Path, "/")
	if path == "" {
		path = "/nacos"
	}
	return u.Scheme + "://" + u.Host + path, nil
}

// Dir returns the profile directory (~/.nacos-admin).
func Dir(home string) string {
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	return filepath.Join(home, ".nacos-admin")
}

// LoadFile parses a single YAML profile file.
func LoadFile(path string) (*Profile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Profile
	if err := yaml.Unmarshal(raw, &p); err != nil {
		return nil, Usagef("invalid profile file %s: %v", path, err)
	}
	return &p, nil
}

// ValidateProfileName rejects names that are empty, unsafe as file names, or
// could escape the profile directory.
func ValidateProfileName(name string) error {
	if name == "" {
		return Usagef("profile name must not be empty")
	}
	if len(name) > 64 {
		return Usagef("profile name %q is too long (max 64 characters)", name)
	}
	for i, r := range name {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-'
		if !ok {
			return Usagef("invalid profile name %q (allowed: letters, digits, '.', '_' and '-')", name)
		}
		if i == 0 && r == '.' {
			return Usagef("invalid profile name %q (must not start with '.')", name)
		}
	}
	return nil
}

// WriteProfile atomically writes <dir>/<name>.yaml with mode 0600.
func WriteProfile(dir, name string, p *Profile) (string, error) {
	if err := ValidateProfileName(name); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	raw, err := yaml.Marshal(p)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, name+".yaml")
	tmp, err := os.CreateTemp(dir, "."+name+".tmp-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return "", err
	}
	return path, nil
}

// LoadProfile loads <dir>/<name>.yaml. A missing file returns (nil, path, nil).
func LoadProfile(dir, name string) (*Profile, string, error) {
	if err := ValidateProfileName(name); err != nil {
		return nil, "", err
	}
	path := filepath.Join(dir, name+".yaml")
	p, err := LoadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, path, nil
		}
		if IsUsage(err) {
			return nil, path, err
		}
		return nil, path, Usagef("read profile %s: %v", path, err)
	}
	return p, path, nil
}

// FileWarning returns a warning when a profile file is readable by group/others.
func FileWarning(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Sprintf("profile file %s has permissions %04o; recommend chmod 600 (it may contain credentials)", path, info.Mode().Perm())
	}
	return ""
}

// ReadCurrent returns the profile named in <dir>/current, or "default".
func ReadCurrent(dir string) string {
	raw, err := os.ReadFile(filepath.Join(dir, "current"))
	if err != nil {
		return "default"
	}
	name := strings.TrimSpace(string(raw))
	if name == "" {
		return "default"
	}
	return name
}

// WriteCurrent records the active profile name in <dir>/current.
func WriteCurrent(dir, name string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "current"), []byte(name+"\n"), 0o600)
}

// ListProfiles returns profile names sorted alphabetically.
func ListProfiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		names = append(names, strings.TrimSuffix(e.Name(), ".yaml"))
	}
	sort.Strings(names)
	return names, nil
}

// ProfileExists reports whether <dir>/<name>.yaml exists.
func ProfileExists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name+".yaml"))
	return err == nil
}

// Sanitize returns a copy of p with credential values masked.
func Sanitize(p Profile) Profile {
	const mask = "***"
	if p.Auth.Password != "" {
		p.Auth.Password = mask
	}
	if p.Auth.AccessKey != "" {
		p.Auth.AccessKey = mask
	}
	if p.Auth.SecretKey != "" {
		p.Auth.SecretKey = mask
	}
	if p.Auth.SecurityToken != "" {
		p.Auth.SecurityToken = mask
	}
	if p.Auth.Token != "" {
		p.Auth.Token = mask
	}
	if p.Auth.ClientSecret != "" {
		p.Auth.ClientSecret = mask
	}
	return p
}

// Secrets returns every non-empty credential value for redaction.
func Secrets(a Auth) []string {
	var out []string
	for _, s := range []string{a.Password, a.AccessKey, a.SecretKey, a.SecurityToken, a.Token, a.ClientSecret} {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
