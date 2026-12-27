package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/devcxl/nacos-admin-cli/internal/apperr"
	"github.com/devcxl/nacos-admin-cli/internal/config"
)

func profileSpec() *CommandSpec {
	list := &CommandSpec{
		Name:     "list",
		Use:      "list",
		Short:    "列出所有 profile",
		Examples: []string{"nacos-admin profile list", "nacos-admin --format table profile list"},
		CustomRun: func(rc *runContext) error {
			st := rc.st
			outOpt, err := st.outputOptions(true)
			if err != nil {
				return err
			}
			dir := config.Dir(st.app.homeDir())
			names, err := config.ListProfiles(dir)
			if err != nil {
				return apperr.Internal(fmt.Sprintf("list profiles: %v", err))
			}
			current := config.ReadCurrent(dir)
			rows := make([]map[string]any, 0, len(names))
			for _, n := range names {
				row := map[string]any{"name": n, "current": n == current}
				if p, _, err := config.LoadProfile(dir, n); err == nil && p != nil {
					row["server"] = p.Server
				}
				rows = append(rows, row)
			}
			b, _ := json.Marshal(rows)
			return RenderData(st.app.Stdout, b, outOpt)
		},
	}
	show := &CommandSpec{
		Name:     "show",
		Use:      "show [name]",
		Short:    "显示 profile 配置（凭证脱敏）",
		Args:     []PosArg{{Name: "name", Usage: "profile 名称（省略时显示当前 profile）", Optional: true}},
		Examples: []string{"nacos-admin profile show", "nacos-admin profile show dev"},
		CustomRun: func(rc *runContext) error {
			st := rc.st
			if len(rc.args) > 1 {
				return apperr.Usage("profile show accepts at most one profile name", "usage: nacos-admin profile show [name]")
			}
			outOpt, err := st.outputOptions(false)
			if err != nil {
				return err
			}
			dir := config.Dir(st.app.homeDir())
			var prof *config.Profile
			var path string
			if len(rc.args) == 1 {
				name := rc.args[0]
				p, pth, err := config.LoadProfile(dir, name)
				if err != nil {
					return apperr.Usage(err.Error(), profileLoadHint(err))
				}
				if p == nil {
					return apperr.Usage(fmt.Sprintf("profile not found: %s", name), "run `nacos-admin profile list` or add it with `nacos-admin profile add <name> --server <url>`")
				}
				prof, path = p, pth
			} else if cf := firstNonEmpty(st.flagConfig, st.app.getenv("NACOS_ADMIN_CONFIG")); cf != "" {
				path = st.app.resolvePath(cf)
				p, err := config.LoadFile(path)
				if err != nil {
					if os.IsNotExist(err) {
						return apperr.Usage(fmt.Sprintf("config file not found: %s", cf), "check --config / NACOS_ADMIN_CONFIG")
					}
					if config.IsUsage(err) {
						return apperr.Usage(err.Error(), "profile files are YAML with server, namespace, timeout and auth sections")
					}
					return apperr.Usage(fmt.Sprintf("read config file %s: %v", cf, err), "")
				}
				prof = p
			} else {
				name := firstNonEmpty(st.flagProfile, st.app.getenv("NACOS_ADMIN_PROFILE"), config.ReadCurrent(dir))
				p, pth, err := config.LoadProfile(dir, name)
				if err != nil {
					return apperr.Usage(err.Error(), profileLoadHint(err))
				}
				if p == nil {
					return apperr.Usage(fmt.Sprintf("profile not found: %s", name), "run `nacos-admin profile list` or add it with `nacos-admin profile add <name> --server <url>`")
				}
				prof, path = p, pth
			}
			if path != "" {
				if w := config.FileWarning(path); w != "" {
					fmt.Fprintf(st.app.Stderr, "warning: %s\n", w)
				}
			}
			b, err := json.Marshal(config.Sanitize(*prof))
			if err != nil {
				return apperr.Internal(err.Error())
			}
			return RenderData(st.app.Stdout, b, outOpt)
		},
	}
	use := &CommandSpec{
		Name:     "use",
		Use:      "use <name>",
		Short:    "切换当前 profile（写入 ~/.nacos-admin/current）",
		Args:     []PosArg{{Name: "name", Usage: "profile 名称"}},
		Examples: []string{"nacos-admin profile use dev"},
		CustomRun: func(rc *runContext) error {
			st := rc.st
			if len(rc.args) != 1 {
				return apperr.Usage("profile use requires exactly one profile name", "usage: nacos-admin profile use <name>")
			}
			name := rc.args[0]
			if err := config.ValidateProfileName(name); err != nil {
				return apperr.Usage(err.Error(), "profile names may only contain letters, digits, '.', '_' and '-'")
			}
			dir := config.Dir(st.app.homeDir())
			if !config.ProfileExists(dir, name) {
				return apperr.Usage(fmt.Sprintf("profile not found: %s", name), "run `nacos-admin profile list` to see available profiles")
			}
			if err := config.WriteCurrent(dir, name); err != nil {
				return apperr.Internal(fmt.Sprintf("write current profile: %v", err))
			}
			return nil
		},
	}
	add := profileAddSpec()
	g := group("profile", "管理连接 profile（~/.nacos-admin/<name>.yaml）", list, show, use, add)
	return g
}

func profileLoadHint(err error) string {
	if err != nil && strings.Contains(err.Error(), "profile name") {
		return "profile names may only contain letters, digits, '.', '_' and '-'"
	}
	return ""
}

func profileAddSpec() *CommandSpec {
	return &CommandSpec{
		Name:  "add",
		Use:   "add <name>",
		Short: "新增或覆盖连接 profile（写入 0600 文件）",
		Args:  []PosArg{{Name: "name", Usage: "profile 名称（字母、数字、. _ -）"}},
		Long: "新增连接 profile，写入 ~/.nacos-admin/<name>.yaml（权限 0600）。\n" +
			"复用全局选项 --server/-n/--timeout/--username/--password-stdin/--token-stdin，并支持 aliyun 与 oidc 字段；省略的值也可来自 NACOS_ADMIN_* 环境变量。\n" +
			"凭证请用 stdin 选项传入；同时使用多个 stdin 选项时按 --password-stdin、--token-stdin、--secret-key-stdin、--security-token-stdin、--client-secret-stdin 顺序各读一行。",
		Examples: []string{
			"printf 'nacos' | nacos-admin profile add default --server http://127.0.0.1:8848/nacos --username nacos --password-stdin --use",
			"printf 'token' | nacos-admin profile add prod --server https://nacos.example.com/nacos --token-stdin --use",
			"nacos-admin profile add local --server 127.0.0.1:8848 --auth-type none",
		},
		Flags: []FlagDef{
			{Name: "auth-type", Type: "string", Usage: "认证方式：none|nacos|aliyun|token|oidc（省略时按字段推断）"},
			{Name: "access-key", Type: "string", Usage: "阿里云 MSE AccessKey（aliyun）"},
			{Name: "secret-key-stdin", Type: "bool", Usage: "从 stdin 读取 aliyun secretKey"},
			{Name: "security-token-stdin", Type: "bool", Usage: "从 stdin 读取 aliyun securityToken（可选）"},
			{Name: "issuer", Type: "string", Usage: "OIDC issuer（用于发现 tokenEndpoint）"},
			{Name: "token-endpoint", Type: "string", Usage: "OIDC token endpoint（可直接指定）"},
			{Name: "client-id", Type: "string", Usage: "OIDC clientId"},
			{Name: "client-secret-stdin", Type: "bool", Usage: "从 stdin 读取 OIDC clientSecret"},
			{Name: "scope", Type: "string", Usage: "OIDC scope（默认 openid）"},
			{Name: "use", Type: "bool", Usage: "写入后设为当前 profile"},
			{Name: "force", Type: "bool", Usage: "覆盖已存在的 profile"},
		},
		CustomRun: runProfileAdd,
	}
}

func runProfileAdd(rc *runContext) error {
	st := rc.st
	if len(rc.args) != 1 {
		return apperr.Usage("profile add requires exactly one profile name", "usage: nacos-admin profile add <name> --server <url> [flags]")
	}
	name := rc.args[0]
	if err := config.ValidateProfileName(name); err != nil {
		return apperr.Usage(err.Error(), "profile names may only contain letters, digits, '.', '_' and '-'")
	}
	outOpt, err := st.outputOptions(false)
	if err != nil {
		return err
	}
	f := rc.cmd.Flags()
	flagStr := func(n string) string {
		v, _ := f.GetString(n)
		return v
	}
	flagBool := func(n string) bool {
		v, _ := f.GetBool(n)
		return v
	}
	env := config.EnvOverrides(st.app.getenv)

	if st.flagPassword != "" && st.flagPasswordStdin {
		return apperr.Usage("cannot combine --password with --password-stdin", "use one of them")
	}
	readStdin := func(enabled bool, flagName string) (string, error) {
		if !enabled {
			return "", nil
		}
		return st.readStdinLine(flagName)
	}
	passwordStdin, err := readStdin(st.flagPasswordStdin, "--password-stdin")
	if err != nil {
		return err
	}
	tokenStdin, err := readStdin(st.flagTokenStdin, "--token-stdin")
	if err != nil {
		return err
	}
	secretKeyStdin, err := readStdin(flagBool("secret-key-stdin"), "--secret-key-stdin")
	if err != nil {
		return err
	}
	securityTokenStdin, err := readStdin(flagBool("security-token-stdin"), "--security-token-stdin")
	if err != nil {
		return err
	}
	clientSecretStdin, err := readStdin(flagBool("client-secret-stdin"), "--client-secret-stdin")
	if err != nil {
		return err
	}

	rawServer := firstNonEmpty(st.flagServer, env.Server)
	if rawServer == "" {
		return apperr.Usage("server is required for profile add", "pass --server <url> or set NACOS_ADMIN_SERVER")
	}
	server, err := config.NormalizeServer(rawServer)
	if err != nil {
		return apperr.Usage(err.Error(), "use a URL like http://127.0.0.1:8848/nacos")
	}
	timeout := firstNonEmpty(st.flagTimeout, env.Timeout, "30s")
	if d, err := time.ParseDuration(timeout); err != nil || d <= 0 {
		return apperr.Usage(fmt.Sprintf("invalid timeout %q", timeout), "use a positive duration such as 30s or 1m")
	}
	namespace := firstNonEmpty(st.flagNamespace, env.Namespace, "public")

	username := firstNonEmpty(st.flagUsername, env.Username)
	password := firstNonEmpty(passwordStdin, st.flagPassword, env.Password)
	token := firstNonEmpty(tokenStdin, env.Token)
	accessKey := firstNonEmpty(flagStr("access-key"), env.AccessKey)
	secretKey := firstNonEmpty(secretKeyStdin, env.SecretKey)
	securityToken := firstNonEmpty(securityTokenStdin, env.SecurityToken)
	issuer := firstNonEmpty(flagStr("issuer"), env.Issuer)
	tokenEndpoint := firstNonEmpty(flagStr("token-endpoint"), env.TokenEndpoint)
	clientID := firstNonEmpty(flagStr("client-id"), env.ClientID)
	clientSecret := firstNonEmpty(clientSecretStdin, env.ClientSecret)
	scope := firstNonEmpty(flagStr("scope"), env.Scope)

	rawAuth := config.Auth{
		Username: username, Password: password,
		AccessKey: accessKey, SecretKey: secretKey, SecurityToken: securityToken,
		Token: token, Issuer: issuer, TokenEndpoint: tokenEndpoint,
		ClientID: clientID, ClientSecret: clientSecret, Scope: scope,
	}
	authType := strings.ToLower(strings.TrimSpace(flagStr("auth-type")))
	if authType == "" {
		switch {
		case st.flagTokenStdin:
			authType = "token"
		case st.flagUsername != "" || st.flagPassword != "" || st.flagPasswordStdin:
			authType = "nacos"
		case flagStr("access-key") != "" || flagBool("secret-key-stdin"):
			authType = "aliyun"
		case flagStr("issuer") != "" || flagStr("token-endpoint") != "" || flagStr("client-id") != "" || flagBool("client-secret-stdin"):
			authType = "oidc"
		case env.AuthType != "":
			authType = strings.ToLower(strings.TrimSpace(env.AuthType))
		default:
			authType = config.InferAuthType(rawAuth)
		}
	}
	auth := config.Auth{Type: authType}
	switch authType {
	case "none":
	case "nacos":
		if username == "" || password == "" {
			return apperr.Usage("auth type nacos requires username and password",
				"pass --username and --password-stdin (or set NACOS_ADMIN_USERNAME/NACOS_ADMIN_PASSWORD)")
		}
		auth.Username, auth.Password = username, password
	case "token":
		if token == "" {
			return apperr.Usage("auth type token requires a token", "pipe the token into --token-stdin (or set NACOS_ADMIN_TOKEN)")
		}
		auth.Token = token
	case "aliyun":
		if accessKey == "" || secretKey == "" {
			return apperr.Usage("auth type aliyun requires accessKey and secretKey",
				"pass --access-key and --secret-key-stdin (or set NACOS_ADMIN_ACCESS_KEY/NACOS_ADMIN_SECRET_KEY)")
		}
		auth.AccessKey, auth.SecretKey, auth.SecurityToken = accessKey, secretKey, securityToken
	case "oidc":
		if issuer == "" && tokenEndpoint == "" {
			return apperr.Usage("auth type oidc requires --issuer or --token-endpoint",
				"set --issuer https://idp.example.com or --token-endpoint <url>")
		}
		if clientID == "" || clientSecret == "" {
			return apperr.Usage("auth type oidc requires clientId and clientSecret",
				"pass --client-id and --client-secret-stdin (or set NACOS_ADMIN_OIDC_CLIENT_ID/NACOS_ADMIN_OIDC_CLIENT_SECRET)")
		}
		if scope == "" {
			scope = "openid"
		}
		auth.Issuer, auth.TokenEndpoint = issuer, tokenEndpoint
		auth.ClientID, auth.ClientSecret, auth.Scope = clientID, clientSecret, scope
	default:
		return apperr.Usage(fmt.Sprintf("unknown auth type %q", authType), "allowed auth types: none, nacos, aliyun, token, oidc")
	}

	dir := config.Dir(st.app.homeDir())
	if config.ProfileExists(dir, name) && !flagBool("force") {
		return apperr.Usage(fmt.Sprintf("profile already exists: %s", name), "pass --force to overwrite it, or choose another name")
	}
	path, err := config.WriteProfile(dir, name, &config.Profile{
		Server:    server,
		Namespace: namespace,
		Timeout:   timeout,
		Auth:      auth,
	})
	if err != nil {
		return apperr.Internal(fmt.Sprintf("write profile: %v", err))
	}
	if st.flagPassword != "" {
		fmt.Fprintln(st.app.Stderr, "warning: --password is visible in process listings and shell history; prefer --password-stdin")
	}
	if flagBool("use") {
		if err := config.WriteCurrent(dir, name); err != nil {
			return apperr.Internal(fmt.Sprintf("write current profile: %v", err))
		}
	}
	current := config.ReadCurrent(dir) == name
	if !current {
		fmt.Fprintf(st.app.Stderr, "warning: profile %q is not active; run `nacos-admin profile use %s` to switch\n", name, name)
	}
	payload, _ := json.Marshal(map[string]any{
		"name":    name,
		"path":    path,
		"server":  server,
		"current": current,
	})
	return RenderData(st.app.Stdout, payload, outOpt)
}
