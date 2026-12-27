# 12: 发布与真实 Nacos 集成验证

**What to build:** 可发布的产物与对真实 Nacos 3.3 的端到端验证：goreleaser 产出多平台二进制与 checksums，tag 触发 release workflow；docker compose 起 Nacos 3.3（鉴权开/关）跑集成测试验证待实测行为；`go install` 可用。

**Blocked by:** 06, 07, 09, 10

**Status:** ready-for-agent

- [ ] goreleaser 配置产出 linux/darwin/windows × amd64/arm64 的 tar.gz/zip 与 checksums.txt；tag `v*` 触发 release workflow，测试通过后创建 release
- [ ] docker compose 提供 Nacos 3.3 单机环境（鉴权开、鉴权关两种模式）；`make test-integration` 启动环境并跑集成测试，另有手动/定时触发的 workflow（不阻塞每个 PR）
- [ ] 集成测试用编译出的 `nacos-admin` 二进制端到端覆盖：`status` 公开端点、`nacos` 登录认证与 403 语义、`api` 逃生舱、Config/Naming/Core 资源命令、上传与下载；并确认待实测点：query vs form 行为、1.2/1.3 返回形态、1.17 返回类型、Pipeline 9.1–9.4 重复路径、403+10001 语义
- [ ] `go install` 路径验证通过（本地 `go install ./cmd/nacos-admin` 后可执行 `nacos-admin version`）；README 安装说明与实际一致
- [ ] dependabot 周检配置（gomod 与 github-actions 两组）已添加；CI 中规格覆盖度检查与全量测试绿
