# 01: Walking skeleton：CLI 骨架 + `status` + 输出/错误基础 + 测试接缝

**What to build:** 一个能真实连上 Nacos 3.x（或假服务）并输出结果的 `nacos-admin`：`version`、`status [cluster|liveness|readiness]`（公开端点，不需要认证）端到端打通「profile 基础加载 → HTTP GET → 解包 `Result` → TOON/JSON/YAML 输出」；同时立起输出/错误契约、自定义 help 模板与 `cli.App.Run(args)` 测试接缝，以及 Makefile 与最小 CI。

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] `nacos-admin version` 输出 CLI 版本（支持 `-ldflags -X main.version` 注入，空值回退 dev）
- [ ] `nacos-admin --server <url> status` 调 `/v3/admin/core/state`，`status liveness` / `status readiness` 调对应端点；默认 TOON 输出解包后的 `data`
- [ ] `--format json|yaml` 输出正确；`--format table` 对 `status` 按资源命令方式处理；未知格式报用法错误
- [ ] `data` 为 null 时 stdout 为空且退出码 0；`--select a,b.c` 点号投影保留嵌套结构且只作用于 `data`
- [ ] 错误写 stderr 单行 `error: <category>: <message>`（可跟 `(http=... nacos_code=...)`，可另起 `hint:` 行）；退出码 0/1/2/4 按成功/业务或服务端/用法/网络正确分类；`--verbose` 把脱敏调试信息写 stderr
- [ ] 自定义 cobra help 模板：用法、一句话说明、对应接口（章节号+方法+路径）、参数/flag（必填/默认/取值）、1–2 个示例，命令标题旁标 `[read]`/`[write]`/`[delete]`
- [ ] `--dry-run` 请求预览基础设施可用：以当前 `--format` 输出结构化请求对象且不发请求
- [ ] 全局 flag `--server`、`-n/--namespace`、`--timeout`、`--format`、`--select`、`--verbose` 可用；profile 文件基础读取（server/namespace/timeout，auth 字段可读但未启用）
- [ ] 存在 `cli.App` 依赖注入接缝（stdout/stderr/stdin、env、工作目录、HTTP 传输），`Run(args)` 返回退出码；用 httptest 假 Nacos 服务覆盖上述行为的测试
- [ ] Makefile 有 `build`、`install`、`test`、`vet`、`fmt`；CI 跑 gofmt 检查、`go vet`、`go test -race`、`go build` 且通过
