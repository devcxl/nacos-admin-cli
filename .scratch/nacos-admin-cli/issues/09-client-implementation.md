# 定客户端实现：手写还是代码生成

Type: grilling
Status: resolved
Blocked by: 03

## 问题

基于 OpenAPI/官方封装调研（票 03），决定 Go 客户端层怎么实现：

- 从 OpenAPI 生成类型/client，还是手写共享 HTTP 层 + 各模块方法
- 数据模型如何表达（强类型 struct vs 通用 map/JSON 透传，尤其 AI 模块的复杂嵌套 JSON 字符串参数）
- 180+ 接口的长期维护方式：资源命令与 `api` 逃生舱各自依赖什么层
- 依赖取舍（HTTP 客户端、TOON/YAML 编码库版本）

产物：客户端实现方案，写入规格。

## Answer

- **架构**：规格驱动表 + 手写传输层 + 响应透传，不引入 oapi-codegen/ogen。
  - 契约基线：Swagger 快照固化到仓库 `spec/api.json`（记录来源 URL `https://nacos.io/swagger/admin/zh/api.json`、版本、sha256）；`make spec-update` 刷新并 diff；自写小生成器（`go generate`）从快照生成 operation 元数据表（path、method、参数与位置、必填、since、deprecated、JSON body/multipart/download），驱动 `api` 逃生舱的参数校验、`--dry-run`、帮助文本与 195 端点覆盖度检查。
  - 传输层 `internal/client` 手写：URL 拼接、认证（票 07）、query/form 编码（GET/DELETE 用 query，POST/PUT 用 form body；4 个 JSON body、6 个 multipart、3 个二进制下载单独处理）、`Result` 解包、错误映射与退出码（票 08）、超时、403 重登重试一次、`--dry-run`、脱敏。
  - 响应不建模：`json.RawMessage` / `map[string]any` 直接交给输出层（TOON/JSON/YAML/table、`--select`）；资源命令的请求参数手写强类型 struct。
- **JSON 字符串参数**：资源命令中 API 要求传 JSON 字符串的参数（`serverSpecification`、`metadata`、`selector`、`callInterfaces`、`selectedItems`、`labels` 等）的 flag 接受内联 JSON 或 `@file.json`（`-` 读 stdin），校验合法后重新序列化为字符串传给 API；`api` 逃生舱原样透传。
- **依赖**：`spf13/cobra`、`gopkg.in/yaml.v3`、`github.com/toon-format/toon-go`、`github.com/go-resty/resty/v2`（HTTP 客户端）；表格用标准库 `text/tabwriter`。
- **超时与重试**：默认超时 30s（`--timeout` / `profile.timeout` 覆盖）；不自动重试（认证 403 重登重试一次除外）；不做批量并发。
- **待验证**：query vs form 的真实服务端行为、快照 3.3.0-RC 与 3.3.1 的差异，留到集成测试（票 11）。
