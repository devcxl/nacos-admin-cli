# 查证是否存在可复用的 OpenAPI/Swagger 规格与官方封装

Type: research
Status: resolved

## 问题

为"客户端手写还是代码生成"的决策收集事实：

- 文档 0.4 节提到的 Swagger 类型文档是什么形态；Nacos 仓库或运行时是否提供 `/v3/admin/*` 的 OpenAPI/Swagger 规格文件（给出路径/URL 与版本）
- 官方 nacos-cli（<https://github.com/nacos-group/nacos-cli>）和 Nacos Maintainer SDK（`nacos-maintainer-client`）的源码结构：是否已有可借鉴的 endpoint 封装、模型定义、认证与错误处理；与运维 API 文档的覆盖差异
- 若存在 OpenAPI 规格：是否足够生成 Go client/类型；若不存在：手写 180+ 接口的维护成本与可行组织方式

产物：研究笔记写到 `docs/research/openapi-and-reuse.md`（分支 `research/openapi-and-reuse`），带来源链接，并给出手写 vs 生成的证据化建议；在票里留指针。

## Answer

- 存在 OpenAPI 3.1.0 静态快照（`https://nacos.io/swagger/admin/zh/api.json`，154 path / 195 operation / 187 schema，`info.version=3.3.0-RC`），与运维 API 文档 154 个 path 完全对齐；但它来自维护者 Swagger 分支（`v3.0-develop-swagger-generator`，springdoc + DocConfig），**不在官方 develop / 3.3.1 源码中，运行时 `/v3/api-docs/admin-api` 不保证存在**。
- 规格把 185 个无 body 写操作的参数全标为 `query`（文档/官方 Java SDK 实际发 form 表单体），58 个参数是 JSON 字符串、70 个泛型 schema 命名、只有 200 响应无错误模型；**够生成类型，不足以直接生成生产可用的 Go client**。
- 官方封装可借鉴：`nacos-maintainer-client`（Java，3.3.1，70 文件/21,470 行）的按模块接口拆分、form/json/multipart 分类、`Result<T>` 业务码与 HTTP 错误分离、401/403 重登录与切 server 重试；`nacos-cli`（Go，HEAD `28574ce`）的 profile + AES-256-GCM 凭证落盘、v3 登录/token 刷新、SPAS 签名、HTTP 错误 hint（仅覆盖 config/skills/agentspecs）。
- 建议：**混合方案**——用规格生成类型/模型与 operation 元数据表（驱动 `api` 逃生舱和覆盖度检查），手写统一传输层（认证、form 编码、错误、重试、multipart/下载）与高频精选命令；先做 types-only 生成 PoC，不要全量手写 195 接口，也不要一键生成 client 直接当核心。

指针：分支 `research/openapi-and-reuse`，文件 `docs/research/openapi-and-reuse.md` @ `98f783ce19e306755276e66cbd88a4453b3ad65c`。
