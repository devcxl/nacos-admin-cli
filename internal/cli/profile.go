package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/devcxl/nacos-admin-cli/internal/apperr"
	"github.com/devcxl/nacos-admin-cli/internal/config"
)

func profileSpec() *CommandSpec {
	list := &CommandSpec{
		Name:     "list",
		Use:      "list",
		Short:    "列出所有 profile",
		Examples: []string{"nacos-admin profile list"},
		CustomRun: func(rc *runContext) error {
			st := rc.st
			outOpt, err := st.outputOptions(false)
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
					return apperr.Usage(err.Error(), "")
				}
				if p == nil {
					return apperr.Usage(fmt.Sprintf("profile not found: %s", name), fmt.Sprintf("run `nacos-admin profile list` or create %s", pth))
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
					return apperr.Usage(err.Error(), "")
				}
				if p == nil {
					return apperr.Usage(fmt.Sprintf("profile not found: %s", name), fmt.Sprintf("run `nacos-admin profile list` or create %s", pth))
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
		Examples: []string{"nacos-admin profile use dev"},
		CustomRun: func(rc *runContext) error {
			st := rc.st
			if len(rc.args) != 1 {
				return apperr.Usage("profile use requires exactly one profile name", "usage: nacos-admin profile use <name>")
			}
			name := rc.args[0]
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
	g := group("profile", "管理连接 profile（~/.nacos-admin/<name>.yaml）", list, show, use)
	return g
}

// profileDir is kept for tests and helpers that need the resolved directory.
func (st *runState) profileDir() string {
	return filepath.Join(st.app.homeDir(), ".nacos-admin")
}

// sanitizePathDisplay keeps absolute paths readable in errors.
func sanitizePathDisplay(p string) string {
	if p == "" {
		return ""
	}
	if cwd, err := os.Getwd(); err == nil && strings.HasPrefix(p, cwd) {
		return strings.TrimPrefix(p, cwd)
	}
	return p
}
