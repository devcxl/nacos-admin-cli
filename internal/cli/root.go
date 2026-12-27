package cli

import (
	"github.com/spf13/cobra"
)

func (st *runState) buildRoot() *cobra.Command {
	cobra.EnableCommandSorting = false
	root := &cobra.Command{
		Use:           "nacos-admin",
		Short:         "面向 Agent 的 Nacos 3.x 运维 API CLI",
		Long:          "nacos-admin 调用 Nacos 3.x 的 /v3/admin/* 运维 API，覆盖 Core、Naming、Config、MCP、A2A、Prompt、Skills、AgentSpec、Pipeline、AI 资源导入与 Agent 管理。\n默认输出 TOON（省上下文），可用 --format json|yaml|table 切换；错误写 stderr 并返回分类退出码。",
		Version:       st.app.Version,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.SetVersionTemplate("nacos-admin {{.Version}}\n")
	st.root = root
	pf := root.PersistentFlags()
	pf.StringVar(&st.flagProfile, "profile", "", "profile 名称（覆盖 NACOS_ADMIN_PROFILE 与 ~/.nacos-admin/current）")
	pf.StringVar(&st.flagConfig, "config", "", "直接指定单个配置文件（忽略 profile 机制）")
	pf.StringVar(&st.flagServer, "server", "", "Nacos 服务地址，如 http://127.0.0.1:8848/nacos")
	pf.StringVarP(&st.flagNamespace, "namespace", "n", "", "命名空间 ID（默认 public）")
	pf.StringVar(&st.flagTimeout, "timeout", "", "请求超时，如 30s（默认 30s）")
	pf.StringVar(&st.flagFormat, "format", "toon", "输出格式：toon|json|yaml|table")
	pf.StringVar(&st.flagSelect, "select", "", "逗号分隔的点号路径，只输出关心的字段，如 a,b.c")
	pf.BoolVar(&st.flagVerbose, "verbose", false, "把脱敏后的请求摘要写到 stderr")
	pf.BoolVar(&st.flagDryRun, "dry-run", false, "只输出将要发送的结构化请求，不发送请求")
	pf.StringVarP(&st.flagOutput, "output", "o", "", "把响应体写入文件（下载类命令与 api 逃生舱）")
	pf.StringVar(&st.flagUsername, "username", "", "用户名（覆盖 profile/env）")
	pf.StringVar(&st.flagPassword, "password", "", "密码（会写 stderr 警告；推荐 --password-stdin）")
	pf.BoolVar(&st.flagPasswordStdin, "password-stdin", false, "从 stdin 第一行读取密码")
	pf.BoolVar(&st.flagTokenStdin, "token-stdin", false, "从 stdin 第一行读取静态 accessToken")

	for _, cs := range st.topSpecs() {
		st.addSpec(root, "", cs)
	}
	return root
}
