// Package cli implements the nacos-admin command tree, output contract and
// error handling. App is the dependency-injection seam used by tests.
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/devcxl/nacos-admin-cli/internal/apperr"
	"github.com/devcxl/nacos-admin-cli/internal/client"
	"github.com/devcxl/nacos-admin-cli/internal/config"
)

// App is the CLI application with injectable I/O, environment, working
// directory, HTTP transport and clock.
type App struct {
	Version   string
	Stdin     io.Reader
	Stdout    io.Writer
	Stderr    io.Writer
	Getenv    func(string) string
	Dir       string
	Home      string
	Transport http.RoundTripper
	Now       func() time.Time
}

// New builds an App with production defaults.
func New(version string) *App {
	if version == "" {
		version = "dev"
	}
	return &App{
		Version: version,
		Stdin:   os.Stdin,
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		Getenv:  os.Getenv,
		Now:     time.Now,
	}
}

type runState struct {
	app  *App
	root *cobra.Command

	flagProfile       string
	flagConfig        string
	flagServer        string
	flagNamespace     string
	flagTimeout       string
	flagFormat        string
	flagSelect        string
	flagOutput        string
	flagUsername      string
	flagPassword      string
	flagPasswordStdin bool
	flagTokenStdin    bool
	flagVerbose       bool
	flagDryRun        bool

	specs map[*cobra.Command]*CommandSpec
	paths map[*cobra.Command]string

	rawArgs []string
	stdin   *bufio.Reader

	resolved *config.Resolved
	secrets  []string
	warned   bool
}

func (a *App) getenv(key string) string {
	if a.Getenv != nil {
		return a.Getenv(key)
	}
	return os.Getenv(key)
}

func (a *App) homeDir() string {
	if a.Home != "" {
		return a.Home
	}
	if h := a.getenv("HOME"); h != "" {
		return h
	}
	h, _ := os.UserHomeDir()
	return h
}

func (a *App) resolvePath(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	dir := a.Dir
	if dir == "" {
		dir, _ = os.Getwd()
	}
	if dir == "" {
		return path
	}
	return filepath.Join(dir, path)
}

func (a *App) newState() *runState {
	return &runState{
		app:   a,
		specs: map[*cobra.Command]*CommandSpec{},
		paths: map[*cobra.Command]string{},
	}
}

// Run executes the CLI with args and returns the process exit code.
func (a *App) Run(args []string) int {
	st := a.newState()
	st.rawArgs = append([]string(nil), args...)
	root := st.buildRoot()
	root.SetArgs(args)
	root.SetOut(a.Stdout)
	root.SetErr(a.Stderr)
	root.SetHelpFunc(st.helpFunc)
	root.SilenceErrors = true
	root.SilenceUsage = true
	root.CompletionOptions.DisableDescriptions = true

	err := root.Execute()
	if err != nil {
		ae := st.toAppError(err)
		st.printError(ae)
		return apperr.ExitCode(ae)
	}
	return apperr.ExitOK
}

func (st *runState) toAppError(err error) *apperr.Error {
	if err == nil {
		return nil
	}
	if ae, ok := apperr.As(err); ok {
		return ae
	}
	msg := err.Error()
	hint := ""
	switch {
	case strings.Contains(msg, "unknown command"):
		hint = unknownCommandHint(msg)
	case strings.Contains(msg, "unknown flag"), strings.Contains(msg, "unknown shorthand flag"):
		hint = "run `nacos-admin <command> --help` to see supported flags"
	case strings.Contains(msg, "flag needs an argument"), strings.Contains(msg, "invalid argument"):
		hint = "run `nacos-admin <command> --help` to see flag syntax"
	}
	return apperr.Usage(msg, hint)
}

// singleLine flattens server messages so stderr always follows the one-line
// error contract and never emits raw control characters.
func singleLine(s string) string {
	var b strings.Builder
	lastSpace := false
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '\t' {
			r = ' '
		}
		if r < 0x20 || r == 0x7f {
			continue
		}
		if r == ' ' {
			if lastSpace {
				continue
			}
			lastSpace = true
		} else {
			lastSpace = false
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

func unknownCommandHint(msg string) string {
	parent := ""
	if i := strings.Index(msg, `for "`); i >= 0 {
		rest := msg[i+5:]
		if j := strings.Index(rest, `"`); j > 0 {
			parent = rest[:j]
		}
	}
	if parent == "" || parent == "nacos-admin" {
		return "run `nacos-admin --help` to list available commands"
	}
	return fmt.Sprintf("run `%s --help` to list available commands", parent)
}

func (st *runState) printError(ae *apperr.Error) {
	if ae == nil {
		return
	}
	// Redact only the dynamic parts: the category and numeric metadata are
	// fixed contract tokens and must survive even if a secret is short.
	line := "error: " + ae.Category + ": " + st.redact(singleLine(ae.Message))
	if ae.HTTPStatus != 0 || ae.NacosCode != nil {
		line += " ("
		first := true
		if ae.HTTPStatus != 0 {
			line += fmt.Sprintf("http=%d", ae.HTTPStatus)
			first = false
		}
		if ae.NacosCode != nil {
			if !first {
				line += " "
			}
			line += fmt.Sprintf("nacos_code=%d", *ae.NacosCode)
		}
		line += ")"
	}
	_, _ = fmt.Fprintln(st.app.Stderr, line)
	if ae.Hint != "" {
		_, _ = fmt.Fprintf(st.app.Stderr, "hint: %s\n", st.redact(singleLine(ae.Hint)))
	}
}

func (st *runState) logf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	_, _ = fmt.Fprintf(st.app.Stderr, "verbose: %s\n", st.redact(msg))
}

func (st *runState) addSecrets(values ...string) {
	for _, v := range values {
		if v != "" {
			st.secrets = append(st.secrets, v)
		}
	}
	sort.Slice(st.secrets, func(i, j int) bool { return len(st.secrets[i]) > len(st.secrets[j]) })
}

func (st *runState) redact(s string) string {
	for _, sec := range st.secrets {
		if sec != "" {
			s = strings.ReplaceAll(s, sec, "***")
		}
	}
	return s
}

func (st *runState) cacheDir() string {
	if xdg := st.app.getenv("XDG_CACHE_HOME"); xdg != "" {
		return filepath.Join(xdg, "nacos-admin")
	}
	return filepath.Join(st.app.homeDir(), ".cache", "nacos-admin")
}

func (st *runState) client(res *config.Resolved) *client.Client {
	return client.New(client.Options{
		Server:      res.Server,
		Namespace:   res.Namespace,
		Timeout:     res.Timeout,
		Auth:        res.Auth,
		CacheDir:    st.cacheDir(),
		ProfileName: res.ProfileName,
		Version:     st.app.Version,
		Verbose:     st.flagVerbose,
		Logf:        st.logf,
		Transport:   st.app.Transport,
		Now:         st.app.Now,
		AddSecret:   func(s string) { st.addSecrets(s) },
	})
}

func (st *runState) resolve() (*config.Resolved, error) {
	if st.resolved != nil {
		return st.resolved, nil
	}
	env := st.app.getenv
	home := st.app.homeDir()
	dir := config.Dir(home)

	configFlag := firstNonEmpty(st.flagConfig, env("NACOS_ADMIN_CONFIG"))
	explicitProfile := firstNonEmpty(st.flagProfile, env("NACOS_ADMIN_PROFILE"))
	var prof *config.Profile
	var profileName, path string
	if configFlag != "" {
		path = st.app.resolvePath(configFlag)
		p, err := config.LoadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, apperr.Usage(fmt.Sprintf("config file not found: %s", configFlag), "check --config / NACOS_ADMIN_CONFIG")
			}
			if config.IsUsage(err) {
				return nil, apperr.Usage(err.Error(), "profile files are YAML with server, namespace, timeout and auth sections")
			}
			return nil, apperr.Usage(err.Error(), "")
		}
		prof = p
		profileName = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	} else {
		profileName = firstNonEmpty(explicitProfile, config.ReadCurrent(dir))
		p, pth, err := config.LoadProfile(dir, profileName)
		if err != nil {
			if config.IsUsage(err) {
				if strings.Contains(err.Error(), "profile name") {
					return nil, apperr.Usage(err.Error(), "profile names may only contain letters, digits, '.', '_' and '-'")
				}
				return nil, apperr.Usage(err.Error(), "profile files are YAML with server, namespace, timeout and auth sections")
			}
			return nil, apperr.Usage(err.Error(), "")
		}
		if p == nil && explicitProfile != "" {
			return nil, apperr.Usage(fmt.Sprintf("profile not found: %s", profileName),
				"run `nacos-admin profile list` or add it with `nacos-admin profile add <name> --server <url>`")
		}
		prof = p
		path = pth
	}

	var warnings []string
	if path != "" {
		if w := config.FileWarning(path); w != "" {
			warnings = append(warnings, w)
		}
	}

	flags := config.Overrides{
		Server:    st.flagServer,
		Namespace: st.flagNamespace,
		Timeout:   st.flagTimeout,
		Username:  st.flagUsername,
		Password:  st.flagPassword,
	}
	if st.flagPassword != "" && st.flagPasswordStdin {
		return nil, apperr.Usage("cannot combine --password with --password-stdin", "use one of them")
	}
	if st.flagPasswordStdin {
		v, err := st.readStdinLine("--password-stdin")
		if err != nil {
			return nil, err
		}
		flags.Password = v
		st.addSecrets(v)
	}
	if st.flagTokenStdin {
		v, err := st.readStdinLine("--token-stdin")
		if err != nil {
			return nil, err
		}
		flags.Token = v
		// Explicit credential flags override the profile auth mode; otherwise
		// a profile with auth.type nacos would silently ignore --token-stdin.
		flags.AuthType = "token"
		st.addSecrets(v)
	}
	if st.flagUsername != "" || st.flagPassword != "" || st.flagPasswordStdin {
		if !st.flagTokenStdin {
			flags.AuthType = "nacos"
		}
	}
	if st.flagPassword != "" {
		warnings = append(warnings, "--password is visible in process listings and shell history; prefer --password-stdin or a profile file")
		st.addSecrets(st.flagPassword)
	}

	res, err := config.Resolve(prof, profileName, config.EnvOverrides(env), flags)
	if err != nil {
		if config.IsUsage(err) {
			return nil, apperr.Usage(err.Error(), configHint(err.Error()))
		}
		return nil, apperr.Usage(err.Error(), "")
	}
	st.addSecrets(config.Secrets(res.Auth)...)
	st.resolved = res
	if !st.warned {
		st.warned = true
		for _, w := range warnings {
			_, _ = fmt.Fprintf(st.app.Stderr, "warning: %s\n", w)
		}
	}
	return res, nil
}

func configHint(msg string) string {
	switch {
	case strings.Contains(msg, "no server configured"):
		return "set --server <url>, NACOS_ADMIN_SERVER, or create a profile with `nacos-admin profile add <name> --server <url>`"
	case strings.Contains(msg, "invalid timeout"):
		return "use a positive duration such as 30s or 1m"
	case strings.Contains(msg, "unknown auth.type"):
		return "allowed auth types: none, nacos, aliyun, token, oidc"
	case strings.Contains(msg, "invalid server"):
		return "use a URL like http://127.0.0.1:8848/nacos"
	}
	return ""
}

func (st *runState) stdinReader() *bufio.Reader {
	if st.stdin == nil {
		st.stdin = bufio.NewReader(st.app.Stdin)
	}
	return st.stdin
}

func (st *runState) readStdinLine(flagName string) (string, error) {
	reader := st.stdinReader()
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", apperr.Usage(fmt.Sprintf("read %s from stdin: %v", flagName, err), "")
	}
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return "", apperr.Usage(fmt.Sprintf("no value on stdin for %s", flagName), "pipe the value on the first line of stdin")
	}
	return line, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
