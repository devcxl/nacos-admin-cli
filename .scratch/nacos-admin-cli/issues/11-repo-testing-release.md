# 定仓库结构、测试与发布流程

Type: grilling
Status: resolved

## 问题

定下工程骨架与质量门禁：

- Go 模块路径、目录布局、包职责划分
- 测试策略：单元测试（TOON 渲染、参数拼装、错误映射）；集成测试是否用 Docker 起 Nacos 3.3（单机 + 鉴权开关两种模式）
- CI：GitHub Actions 的检查项（build/test/lint）
- 发布：goreleaser 配置范围（linux/darwin/windows × amd64/arm64）、版本号与 tag 规则、`go install` 可用性
- Makefile / 常用开发命令

产物：仓库结构、测试与发布方案，写入规格。

## Answer

- **模块与命名**：Go 模块 `github.com/devcxl/nacos-admin-cli`，仓库名 `nacos-admin-cli`，二进制 `nacos-admin`（`go install github.com/devcxl/nacos-admin-cli/cmd/nacos-admin@latest`）。版本号 semver，`-ldflags -X main.version` 注入，`nacos-admin version` 输出，User-Agent `nacos-admin/<version>`。
- **目录布局**：

```text
cmd/nacos-admin/main.go        # 仅装配（注入 I/O、version、os.Exit）
internal/cli/                  # cobra 命令树、自定义 help、schema、输出渲染（TOON/JSON/YAML/table、--select）、错误与退出码
internal/client/               # HTTP 传输（resty）、认证（none/nacos/aliyun/token/oidc）、token 缓存、错误映射、dry-run
internal/config/               # profile 加载、优先级、权限检查
internal/spec/                 # 生成的 operation 元数据表 + 覆盖度检查（go:generate）
spec/api.json                  # 固化 Swagger 快照（来源 URL、版本、sha256）
skills/nacos-admin/SKILL.md    # OpenCode skill
AGENTS.md                      # 含 Agent 接入片段
scripts/                       # 辅助脚本（spec 刷新等）
Makefile
.goreleaser.yaml
.github/workflows/{ci,release}.yml
```

- **测试**：单元测试用 `httptest` 模拟服务端（参数编码 query/form、SPAS 签名、错误映射、TOON 渲染、`--select`、`--all` 翻页、`--dry-run`、token 缓存与 403 重登重试）；`make test-integration` 用 docker compose 起 Nacos 3.3（鉴权开/关两种模式）验证 query/form 行为、上传下载、403 语义；集成测试按需跑（手动/定时触发），不阻塞每个 PR。
- **发布**：goreleaser 交叉编译 linux/darwin/windows × amd64/arm64，tar.gz/zip + checksums.txt；GitHub Actions tag `v*` 触发 release workflow，测试通过后发布。
- **CI**：`ci.yml` 跑 gofmt 检查、`go vet`、`go test -race`、`go build`、规格覆盖度检查（生成表与 `spec/api.json` 一致）；Action 固定 commit SHA、最小权限；`release.yml` 由 tag `v*` 触发；dependabot 周检；集成测试单独手动/定时 workflow。
- **Makefile 目标**：`build`、`install`、`test`、`vet`、`fmt`、`test-integration`、`spec-update`、`dist`。
- **版本演进**：以 `spec/api.json` 快照刷新（`make spec-update` + diff）与 operation 表 `deprecated` 标记为准；废弃接口不包装为资源命令、只走 `api` 并在帮助里标注。
