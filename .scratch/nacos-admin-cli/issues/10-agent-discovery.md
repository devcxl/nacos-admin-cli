# 定 Agent 接入与命令可发现性设计

Type: grilling
Status: open

## 问题

面向 Agent 的 CLI 需要让 Agent 低成本发现和正确调用命令：

- `--help` 文本的信息密度与结构；是否提供机器可读的自描述（如 `nacos-admin schema` / `--help-json`）
- 命令的只读/写/删除属性是否暴露给 Agent（如帮助里标注、schema 字段）
- 是否随仓库提供 Agent 接入材料（OpenCode skill、AGENTS 片段、示例集）
- 错误信息如何写成 Agent 能自我纠正的提示（缺参数、认证失败、版本不匹配）

产物：Agent 接入与可发现性设计，写入规格。
