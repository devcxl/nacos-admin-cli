package cli

import (
	"fmt"
)

func versionSpec() *CommandSpec {
	return &CommandSpec{
		Name:     "version",
		Use:      "version",
		Short:    "输出 nacos-admin 版本号",
		Long:     "输出当前 nacos-admin 版本号（构建时可通过 -ldflags -X main.version 注入）。",
		Examples: []string{"nacos-admin version"},
		CustomRun: func(rc *runContext) error {
			_, err := fmt.Fprintf(rc.st.app.Stdout, "nacos-admin %s\n", rc.st.app.Version)
			return err
		},
	}
}
