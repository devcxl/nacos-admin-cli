# 调研用户已有 Go CLI 项目的工程约定

Type: research
Status: resolved

## 问题

查看用户现有项目（重点 `/home/devcxl/Projects/v2ex-cli`，可顺带看其他 Go CLI 项目）的约定，作为 `nacos-admin` 规格的对齐依据：

- cobra 命令组织、参数与全局 flag 风格、输出格式处理
- 配置文件/profile 位置与加载优先级、环境变量约定
- 目录布局、Makefile、测试组织、CI/发布（goreleaser 等）
- 有哪些可直接借鉴或应避免的做法

产物：研究笔记写到 `docs/research/cli-conventions.md`（分支 `research/cli-conventions`），带文件路径引用；在票里留指针。

## Answer

- 用户现有 Go CLI 均零框架：`v2ex-cli` 手写 flag 解析/帮助/错误 envelope，`computer-use` 用 `flag.NewFlagSet` 按子命令分文件；没有 cobra 先例，`nacos-admin` 用 cobra 需自行统一错误输出、退出码（0/1/2）与帮助风格。
- 可直接借鉴 `v2ex-cli`：`App` 依赖注入 + `httptest` 全覆盖、TTY 自适应 text/JSON、`code/message/hint` 错误走 stderr 且 stdout 为空、解析失败仍按请求格式报错、密钥脱敏、变更前校验、Actions 固定 SHA + 最小权限 + 幂等发布、跨平台打包脚本 + checksums。
- 没有配置文件/profile 先例（`v2ex-cli` 仅 env + 当前目录 `.env`；最接近的是 `coding-plan-usage` 的 `~/.config/<app>/config.json` + `<APP>_CONFIG` 覆盖）；也没有 goreleaser 先例，发布均为手写脚本/workflow。
- 应避免照搬：`.env` 按 CWD 查找、单文件巨型 switch、直接透传上游 envelope、强制 `--yes` 确认（nacos-admin 已定 `--dry-run` 不强制确认）；无真实服务集成测试先例，Docker 集成需新设计。
- 详见分支 `research/cli-conventions`，文件 `docs/research/cli-conventions.md` @ `21cd9ff`（worktree `/tmp/opencode/wt-cli-conventions`）。
