# 地图：nacos-admin — 面向 Agent 的 Nacos 3.x 运维 CLI

Type: map
Status: open

## 终点

一份可交接的实现规格与命令树设计：`nacos-admin`（Go）覆盖 Nacos 3.x `/v3/admin/*` 全部 11 个模块，按 Agent 使用方式设计。地图走到所有决策票关闭、路径清晰为止，不写实现代码。

## Notes

- 领域：Nacos 3.x 运维 API（<https://nacos.io/docs/latest/manual/admin/admin-api/>），全量 11 个模块：Core、Naming、Config、MCP、A2A、Prompt、Skills、AgentSpec、Pipeline、AI 资源导入、Agent 管理。
- 画图阶段已定的基础决定：
  - 语言 Go；CLI 框架 cobra；独立新工具（不复用官方 nacos-cli）
  - 命令模型：精选资源命令 + `api` 通用逃生舱
  - 输出默认 TOON，`--format json|yaml|table`；错误走 stderr + 非零退出码
  - 认证：无认证 + Nacos 用户名/密码 + 阿里云 MSE AK/SK + OIDC/OAuth2 全部支持
  - 版本兼容：仅 Nacos 3.x `/v3/admin/*`
  - 写操作：删除类支持 `--dry-run`，不强制确认
  - 命令名 `nacos-admin`；分发 `go install` + GitHub Releases
- 追踪器：本地 markdown（`.scratch/nacos-admin-cli/`）。Wayfinding 操作约定见 `~/.config/opencode/skills/developer/setup-workflow/issue-tracker-local.md`。
- 常设偏好：轻量低依赖、Linux 原生、CLI/自动化优先；中文、先结论后原因；规格只写结论不写过程。
- 可加载 skill：grilling、domain-modeling；研究票用 research。
- 每个会话最多解决一张票（research 票除外）。

## 已定决策

<!-- 每张关闭的票一行：标题（链接）：一句话结论 -->

## 尚未明确

- 各模块接口升级为资源命令的粒度与参数取舍
- 分页/游标/大结果集在 Agent 侧的呈现与截断策略
- 重试、超时、并发与幂等语义
- `--format table` 的列选择与人类可读模式细节
- 多 profile 切换、凭证安全存储细节
- 版本演进与 API 废弃跟进策略
- README / Agent 接入文档结构

## 范围之外

- MCP server 模式（官方已有 Nacos MCP，本工具只做 CLI）
- 控制台 UI / 交互式 REPL（官方 nacos-cli 已有交互模式）
- Nacos 2.x 及 v1/v2 Admin API 兼容
- 业务应用运行时客户端 SDK 能力（读配置、注册实例等；仅运维/管理面）
- 改造或 fork 官方 nacos-cli
