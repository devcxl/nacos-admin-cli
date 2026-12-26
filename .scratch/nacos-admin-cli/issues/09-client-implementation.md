# 定客户端实现：手写还是代码生成

Type: grilling
Status: open
Blocked by: 03

## 问题

基于 OpenAPI/官方封装调研（票 03），决定 Go 客户端层怎么实现：

- 从 OpenAPI 生成类型/client，还是手写共享 HTTP 层 + 各模块方法
- 数据模型如何表达（强类型 struct vs 通用 map/JSON 透传，尤其 AI 模块的复杂嵌套 JSON 字符串参数）
- 180+ 接口的长期维护方式：资源命令与 `api` 逃生舱各自依赖什么层
- 依赖取舍（HTTP 客户端、TOON/YAML 编码库版本）

产物：客户端实现方案，写入规格。
