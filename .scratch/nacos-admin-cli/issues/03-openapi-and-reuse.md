# 查证是否存在可复用的 OpenAPI/Swagger 规格与官方封装

Type: research
Status: open

## 问题

为"客户端手写还是代码生成"的决策收集事实：

- 文档 0.4 节提到的 Swagger 类型文档是什么形态；Nacos 仓库或运行时是否提供 `/v3/admin/*` 的 OpenAPI/Swagger 规格文件（给出路径/URL 与版本）
- 官方 nacos-cli（<https://github.com/nacos-group/nacos-cli>）和 Nacos Maintainer SDK（`nacos-maintainer-client`）的源码结构：是否已有可借鉴的 endpoint 封装、模型定义、认证与错误处理；与运维 API 文档的覆盖差异
- 若存在 OpenAPI 规格：是否足够生成 Go client/类型；若不存在：手写 180+ 接口的维护成本与可行组织方式

产物：研究笔记写到 `docs/research/openapi-and-reuse.md`（分支 `research/openapi-and-reuse`），带来源链接，并给出手写 vs 生成的证据化建议；在票里留指针。
