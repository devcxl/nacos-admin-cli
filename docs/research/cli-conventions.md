# 调研：用户已有 Go CLI 项目的工程约定

日期：2026-12-27
目的：为 `nacos-admin` 的命令组织、配置模型、输出契约与仓库/发布方案提供对齐依据。
范围：重点阅读 `/home/devcxl/Projects/v2ex-cli`；对照 `/home/devcxl/Projects/computer-use`、`/home/devcxl/Projects/OtherProjects/agent-mesh`、`/home/devcxl/Projects/OtherProjects/coding-plan-usage`；确认 `/home/devcxl/Projects` 下不存在任何 `.goreleaser*` 配置，也没有项目在 `go.mod` 中依赖 `cobra`。

## 结论摘要

1. 用户现有 Go CLI 均为**零框架/标准库优先**：`v2ex-cli` 手写参数解析与帮助，`computer-use` 用 `flag.NewFlagSet` 按子命令分文件；没有使用 cobra 的先例。`nacos-admin` 已定 cobra，属于有意的升级，需自行承担命令树与帮助一致性。
2. `v2ex-cli` 是成熟度最高的 CLI 参考：依赖注入的 `App` 结构、`httptest` 全覆盖、TTY 自适应输出、结构化错误码 + 退出码、破坏性操作 `--yes`、密钥脱敏、手写跨平台发布脚本 + 最小权限 Actions。这些做法可直接借鉴。
3. 现有项目**没有配置文件/profile 机制**（`v2ex-cli` 只有环境变量 + 当前目录 `.env`；`coding-plan-usage` 的 `~/.config/<app>/config.json` + `<APP>_CONFIG` 覆盖是最接近的配置先例），`nacos-admin` 的多 profile 与认证模型需要新建约定。
4. 现有项目**没有使用 goreleaser**，发布靠 `scripts/build-release.sh` 或 workflow 内联 `go build` + `gh release`；`nacos-admin` 若采用 goreleaser 属于新引入的工具链，应在票 11 明确取舍。
5. 测试均为 mock/单测为主，没有真实服务集成测试先例；`nacos-admin` 票 11 讨论的 Docker 起 Nacos 3.3 集成测试没有现成模式可抄。

## 一、v2ex-cli（主要参考）

路径：`/home/devcxl/Projects/v2ex-cli`，`go.mod` 仅 `module github.com/devcxl/v2ex-cli` + `go 1.22`，零第三方依赖。

### 1.1 cobra 命令组织与 flag 风格

- **未使用 cobra**。命令定义是 `internal/cli/commands.go:41` 的 `commandSpecs` map（`key`、`group`、`args`、`minArgs/maxArgs`、`allowedFlags`、`supportsSelect`），由 `resolveCommand`（`internal/cli/commands.go:63`）手工分发两级子命令（如 `notifications list`、`topics replies`）。
- 全局 flag 白名单在 `internal/cli/commands.go:21`（`globalFlagNames`），`validateFlags`（`internal/cli/commands.go:133`）拒绝“不适用于当前命令”的 flag；`--select` 仅查询命令可用。
- 参数解析在 `internal/cli/flags.go:74`（`parseArgs`）：所有 flag 可出现在任意位置，支持 `--name=value`、`-p2`、`-fjson`、布尔短选项聚合 `-yh`；`--` 之后全为位置参数；**值不能以 `-` 开头**（防止 `--select --help` 吞掉 `--help`，见 `internal/cli/flags.go` 中 `assign` 注释）。
- flag 风格（`internal/cli/flags.go:22` `flagDefs`）：
  - 输出：`-f, --format <auto|json|text>`、`--json`（等价 `--format json`，与 `--format text` 冲突报 `option_conflict`）、`--compact`、`--select <a,b.c>`（点号路径投影，隐含 JSON）。
  - 连接：`--base-url`（非回环强制 https）、`--timeout <duration>`。
  - 交互：`-y, --yes` 跳过变更确认。
  - 其他：`-h/--help`、`--version`、`-p/--page`、`--scope`、`--expiration`、`--duration`、`--show-token`。
- 帮助是手写字符串：`internal/cli/help.go:5`（`topHelp`）、`groupHelp`、`leafHelp`、`helpFor`（`internal/cli/help.go:322`）。每条命令帮助包含“用法 / 对应接口 / 参数 / 选项 / 说明 / 示例”，中文编写。
- 命令别名/省略：`notifications` 等价 `notifications list`，`token` 等价 `token show`。

### 1.2 输出格式处理

- 输出模式解析在 `internal/cli/output.go:19`（`resolveOutput`）：`auto` 时 TTY 输出 text、管道/重定向输出 JSON（`pickFormat`，`internal/cli/flags.go:244`）；`--compact`/`--select` 强制 JSON，与 `--format text` 同时出现报用法错误。
- JSON 输出保留上游 API envelope 全字段，`encoding/json` 关闭 HTML 转义、保留大整数（`UseNumber`）、可选缩进（`internal/cli/output.go:146` `writeJSONResponse`）；`--select` 只投影 `result` 对象/数组，支持点号路径并保持嵌套结构（`projectResult`/`projectObject`）。
- 文本渲染独立在 `internal/cli/render.go`（509 行），与 API 响应结构解耦；测试包含“文本输出过滤终端控制字符”（`internal/cli/app_test.go:1282`）。
- 错误：`internal/cli/errors.go:11` `cliError{Code, Message, Status, RateLimit, Hint, Usage}`；文本模式向 stderr 输出 `错误/用法错误: ...` + `提示: ...`（`internal/cli/app.go:292` `fail`），JSON 模式向 stderr 输出 `{"success":false,"error":{...}}`（`internal/cli/errors.go:67` `errorEnvelope`），**错误时 stdout 为空**。
- 退出码（`internal/cli/errors.go:21`）：0 成功；1 认证/API/网络/输出错误；2 用法或参数错误。
- 参数解析失败时用 `detectOutputIntent`（`internal/cli/flags.go`）扫描原始参数，保证错误也按用户请求的 JSON/text 模式输出。
- 变更操作确认（`internal/cli/app.go:269` `requireConfirmation`）：TTY 且 text 时交互 `[y/N]`（写 stderr），非交互或 JSON 必须 `--yes`，否则返回 `confirmation_required`（退出码 2）且**不发请求**；确认检查先于读取令牌。

### 1.3 配置/profile 与环境变量

- **无配置文件、无 profile 概念**。
- 认证只支持单一 token：`V2EX_TOKEN` 环境变量优先，其次当前工作目录 `.env` 文件中的 `V2EX_TOKEN`（`internal/v2ex/env.go:17` `ResolveToken`，自写 dotenv 解析，支持引号、转义、行内注释、BOM、`export ` 前缀）。
- 配置来源优先级实质为：flag（`--base-url`/`--timeout`）> 环境变量 > `.env` > 代码内默认值（`v2ex.DefaultBaseURL`、`DefaultTimeout`）。
- `.env.example` 只列空值占位，`.gitignore` 忽略 `.env` 与 `.env.*` 但保留 `.env.example`。
- 安全：错误消息中 token 替换为 `[REDACTED]`（`internal/v2ex/client_test.go:358` 有测试）；`token show` 文本模式默认遮挡令牌（`--show-token` 才显示）；smoke 脚本不 source、不打印 `.env`。

### 1.4 目录布局

```text
cmd/v2ex/main.go          # 仅装配 cli.App（注入 I/O、TTY、Getenv、Dir、Location）并 os.Exit
cmd/v2ex/tty_{linux,bsd,other}.go  # 平台相关 TTY 检测
internal/cli/             # app.go/commands.go/flags.go/help.go/output.go/render.go/errors.go
internal/v2ex/            # client.go/types.go/env.go（API 客户端与令牌解析）
scripts/build-release.sh  # 跨平台打包 + checksums
scripts/smoke.sh          # 真实 API 只读冒烟
Makefile / README.md / .github/
```

- 依赖注入核心：`internal/cli/app.go:17` `App{Version, Stdin, Stdout, Stderr, StdinIsTTY, StdoutIsTTY, Getenv, Dir, Location}`，`main` 在 `cmd/v2ex/main.go` 接线，测试直接构造 `App`。
- 版本注入：`var version = "0.1.1"` 在 `cmd/v2ex/main.go`，由 `-ldflags "-X main.version=..."` 覆盖；空值回退 `dev`。
- 用户可见版本串 `v2ex <version>`，User-Agent `v2ex-cli/<version>`。

### 1.5 Makefile

`/home/devcxl/Projects/v2ex-cli/Makefile`：`build`（`bin/v2ex`，`-ldflags -X main.version`）、`install`（`go install`）、`test`（`go test ./...`）、`vet`、`fmt`（`gofmt -w cmd internal`）、`dist`（调用 `scripts/build-release.sh`）、`smoke`（先 build，传 `V2EX_BIN` 给 smoke.sh）、`clean`。变量 `GO ?= go`、`VERSION ?= 0.1.1`。无 lint 工具（未用 golangci-lint），无 `-race` 默认目标（race 在 CI 中跑）。

### 1.6 测试组织

- 全部 `net/http/httptest` 模拟 API，不访问真实服务、不消耗配额。
- `internal/cli/test_helpers_test.go`：集中存放 JSON fixture 与测试辅助（502 行）。
- `internal/cli/app_test.go`（1322 行）按行为分组：`TestHelpAndVersion`、`TestReadCommandsJSON`、`TestReadCommandsText`、`TestMutationCommands`、`TestInteractiveConfirmation`、`TestOutputModesAndSelect`、`TestAPIErrors`、`TestAuthResolution`、`TestValidationErrors`、`TestUnicodeAndEscapedPaths`、`TestOutputConflictErrorFormatting`、`TestParseErrorsRespectOutputIntent`、`TestSelectStrictResultShapes`、`TestJSONPreservesUnknownFieldsAndLargeIntegers`、`TestTextOutputStripsTerminalControls`、`TestPlanHelpers`。
- `internal/v2ex/client_test.go`（537 行）：请求构造、错误映射、超时、网络错误、令牌脱敏、URL 归一化、`ResolveToken` 优先级。
- 真实服务冒烟独立为 `scripts/smoke.sh`：依赖 `jq`，只跑只读接口和错误路径（无效令牌、缺 `--yes`、非法参数），断言退出码与 JSON shape，不包含变更请求。

### 1.7 CI / 发布

- **没有 goreleaser**；发布由 `scripts/build-release.sh`（2000 字节级 bash）完成：校验 semver、检查工具、6 个目标（linux/darwin/windows × amd64/arm64）、`CGO_ENABLED=0`、`-trimpath`、`-ldflags "-s -w -X main.version=..."`，tar.gz/zip 内含二进制 + README，生成 `checksums.txt`。
- `.github/workflows/ci.yml`：触发 `push main`、PR、`workflow_dispatch`；`permissions: contents: read`；PR 上 `cancel-in-progress`；3 个 job：
  - `lint`：gofmt 检查、`go vet ./...`、`bash -n scripts/*.sh`。
  - `test`：矩阵 `ubuntu/macos/windows` × Go `1.22.x`/`stable`（排除 macOS+1.22 并注释原因），Ubuntu+stable 跑 `-race -coverprofile` 并把覆盖率写入 `$GITHUB_STEP_SUMMARY`。
  - `build`：跑 `scripts/build-release.sh 0.0.0-ci`、校验 checksums、解压 Linux 二进制验证 `--version`。
  - 所有 Action 固定到完整 commit SHA（带 `# vX.Y.Z` 注释）；`setup-go` 用 `go-version-file: go.mod`，因无第三方模块显式 `cache: false`。
- `.github/workflows/release.yml`：触发 `v*` tag 或 `workflow_dispatch` 输入已有 tag；`verify` job 校验 tag 正则、gofmt、vet、`go test -race`、脚本语法；`release` job 单独授予 `contents: write`，构建、校验 checksums、smoke 解压产物，再 `gh release create --verify-tag --generate-notes`，已存在则 `gh release upload --clobber`（重跑幂等），带 `-` 的 tag 自动 `--prerelease`。
- `.github/dependabot.yml`：weekly，分 `github-actions`（前缀 `ci`）与 `gomod`（前缀 `chore`）两组。

## 二、其他 Go 项目的补充对照

### 2.1 computer-use（`/home/devcxl/Projects/computer-use`）

- 标准库 `flag.NewFlagSet` 按子命令分文件：`cmd/computer-use/main.go:22` 按 `os.Args[1]` switch 分发到 `cmd_run.go`、`cmd_mcp.go`、`cmd_ocr.go`、`cmd_probe.go`、`cmd_smoke.go`、`cmd_a11y_probe.go`、`cmd_ui_probe.go`，各文件 `flag.NewFlagSet` 定义自己的 flag。
- 单一入口 `cmd/computer-use`，`internal/` 按领域包（`a11y`、`action`、`agent`、`vision`、`ocr`、`mcpserver` 等）。
- CI（`.github/workflows/ci.yml`）：vet、gofmt、`go test -race -count=1 ./...`、CGO 与静态两种构建、VitePress 文档构建；release workflow 内联多平台 `go build` + Arch 包 + draft release（`.github/workflows/release.yml`），同样没有 goreleaser。
- 配置通过环境变量（如 `MYGO_GPU` 类似开关在 `coding-plan-usage`），模型缓存放 `~/.cache/computer-use/`。

### 2.2 agent-mesh（`/home/devcxl/Projects/OtherProjects/agent-mesh`）

- `Makefile` 只做便捷封装（`test-unit`/`test-db`/`test-desktop`），注释明确“CI 直接跑等价命令”，并特意 `env -u DATABASE_URL` 保证单测跳过集成测试。
- CI 使用 Postgres service 容器、gitleaks 秘密扫描、工具版本固定在 `env`；注释提醒 **job id 是分支保护引用的 context，不要加 `name:` 覆盖**（`.github/workflows/ci.yml:32`）。
- 多模块：`cmd/agent-desktop` 有独立 `go.mod`，测试用 `GOWORK=off` 隔离。

### 2.3 coding-plan-usage（`/home/devcxl/Projects/OtherProjects/coding-plan-usage`）

- 非 CLI，是 MyGo 桌面应用，但提供了用户最接近的**配置先例**：`~/.config/coding-plan-usage/config.json`，可用 `CODING_PLAN_USAGE_CONFIG` 指定其他路径（`README.md:53`）；另有 `~/.config/coding-plan-usage/ui-state.json`、`accounts.json`。
- 凭据来源优先级有明确文档：应用配置文件（推荐）→ 环境变量（作为额外账号追加并去重）→ 工具自身登录文件（`README.md:35-49`）。
- `config.example.json` 作为模板提交；release 校验 tag 与 `mygo.json` 版本一致（`.github/workflows/release.yml`）。

## 三、可直接借鉴

| 做法 | 出处 | 对 nacos-admin 的价值 |
| --- | --- | --- |
| 依赖注入的 `App` + `httptest` 单测，入口只接线 | `v2ex-cli/internal/cli/app.go:17`、`cmd/v2ex/main.go` | cobra 命令可用 `NewRootCmd(deps)` 复用同一思路，测试无需真实 Nacos |
| `auto` 输出：TTY 人类可读、管道 JSON | `v2ex-cli/internal/cli/flags.go:244` | 与“面向 Agent”定位一致，可扩展到 TOON/JSON/table |
| 结构化错误 `code/message/hint` + 退出码 2 区分用法错误 + 错误走 stderr 且 stdout 为空 | `v2ex-cli/internal/cli/errors.go`、`app.go:292` | 直接支撑票 08 的错误契约 |
| 参数解析失败仍按请求的输出模式报错 | `v2ex-cli/internal/cli/flags.go` `detectOutputIntent` | Agent 始终能解析到 JSON 错误 |
| 非交互/结构化输出下变更操作强制 `--yes` 且先校验后发请求 | `v2ex-cli/internal/cli/app.go:269` | 可参考做写操作安全门（注意 nacos-admin 已定“删除类 `--dry-run`，不强制确认”，需按已定方向调整） |
| 凭据永不回显，错误中脱敏；示例配置只留空值 | `v2ex-cli/internal/v2ex/env.go`、`.env.example` | 支撑票 07 的凭证安全 |
| 帮助文本包含“对应接口 + 示例 + 中文说明” | `v2ex-cli/internal/cli/help.go` | 给 nacos-admin 每模块命令写 cobra `Long/Example` 的模板 |
| 严格校验 flag 适用范围、冲突选项显式报错 | `v2ex-cli/internal/cli/commands.go:133`、`output.go:19` | 避免 Agent 误用产生静默行为 |
| 跨平台构建脚本 + checksums + 解压后 `--version` 冒烟 + 幂等发布 | `v2ex-cli/scripts/build-release.sh`、`.github/workflows/release.yml` | 票 11 可直接复用，或作为 goreleaser 的替代基线 |
| Actions 固定 commit SHA、默认只读权限、release job 单独提权、PR 取消旧运行、dependabot 分组 | `v2ex-cli/.github/workflows/ci.yml`、`dependabot.yml` | 仓库安全基线 |
| Makefile 保持薄封装，CI 显式跑命令 | `v2ex-cli/Makefile`、`agent-mesh/Makefile` | 降低本地/CI 漂移 |
| 配置文件放 `~/.config/<app>/`，示例文件提交仓库，环境变量可覆盖路径 | `coding-plan-usage/README.md:53` | 票 07 profile 路径与覆盖方式的先例 |

## 四、应避免或需注意

1. **手写 parser + 手写帮助的维护成本**：`v2ex-cli` 为 12 条命令已写出 347 行帮助字符串和 1322 行 CLI 测试；`nacos-admin` 覆盖 11 个模块的命令树，已定 cobra 是合理选择，但要注意 cobra 默认行为（flag 位置、错误前缀、`--help` 输出格式、退出码）与上述习惯的差异，需要显式统一错误输出与退出码。
2. **无配置/profile 先例**：`v2ex-cli` 的 `.env` 只在**当前目录**查找（`ResolveToken(getenv, dir)`），隐含依赖 CWD；`nacos-admin` 多 profile 应使用固定用户配置目录（如 `~/.config/nacos-admin/`）+ 显式 `--profile`/`--config`/环境变量覆盖，避免 CWD 魔法，同时注意文件权限与 token 缓存。
3. **单文件偏大**：`v2ex-cli/internal/cli/commands.go` 459 行、`app.go` 310 行、`render.go` 509 行，尚可；nacos-admin 模块更多，应按模块拆分命令文件与渲染器，避免复制成巨型 switch。
4. **输出契约不同**：v2ex 直接透传上游 JSON envelope 并让 `--select` 投影 `result`；nacos-admin 已定默认 TOON、`--format json|yaml|table`，需要自己定义稳定的结果包装与分页 meta，不能照搬“透传上游”。
5. **确认策略不同**：v2ex 对全部变更强制确认；nacos-admin 地图已定“删除类支持 `--dry-run`，不强制确认”，借鉴时应只取“非交互安全、先校验后发请求、错误前置”的原则，不照搬强制 `--yes`。
6. **没有 goreleaser 先例**：若票 11 决定用 goreleaser，需要新增 `.goreleaser.yaml` 与工作流改造；若想零新依赖，可沿用 `build-release.sh` 模式（但 `go install` 可用性仍需保证 `cmd/nacos-admin` 路径与模块路径正确）。
7. **无静态检查器**：现有项目只用 `gofmt` + `go vet`，没有 golangci-lint；保持轻量可沿用，但 nacos-admin 代码量更大，可考虑补一个轻量 lint。
8. **无真实服务集成测试先例**：v2ex 全部 mock，smoke 依赖真实 token 且只读；nacos-admin 票 11 的 Docker Nacos 3.3 集成测试是新增能力，需自行设计 compose/健康检查/鉴权开关两套模式。
9. **Go 版本差异**：v2ex-cli `go 1.22`，computer-use/agent-mesh/coding-plan-usage 用 `go 1.27.x`（环境较新）；nacos-admin 需明确 `go.mod` 最低版本，并像 v2ex 那样在 CI 覆盖最低版本。

## 五、未知与未验证

- 未查看 `v2ex-cli` 的 git 历史与 issue，无法判断上述约定是有意规范还是单项目习惯。
- 未检查用户是否在其他机器/私有仓库有 cobra 或 goreleaser 项目；本次只覆盖 `/home/devcxl/Projects` 与 `~/.config/opencode/skills`（skills 目录下只有 skill 自带脚本，无独立 CLI 项目）。
- `~/.config/opencode/skills` 中的 shell 脚本属于 skill 模板（如 `shell-bundling/templates`），与 Go CLI 工程约定无直接关系，未纳入结论。
- 未实际运行任何项目的测试或构建；以上均为静态阅读结论。
