# 定 Agent 接入与命令可发现性设计

Type: grilling
Status: resolved

## 问题

面向 Agent 的 CLI 需要让 Agent 低成本发现和正确调用命令：

- `--help` 文本的信息密度与结构；是否提供机器可读的自描述（如 `nacos-admin schema` / `--help-json`）
- 命令的只读/写/删除属性是否暴露给 Agent（如帮助里标注、schema 字段）
- 是否随仓库提供 Agent 接入材料（OpenCode skill、AGENTS 片段、示例集）
- 错误信息如何写成 Agent 能自我纠正的提示（缺参数、认证失败、版本不匹配）

产物：Agent 接入与可发现性设计，写入规格。

## Answer

- **`--help`**：自定义 cobra 帮助模板，包含用法、一句话说明、对应接口（章节号 + 方法 + 路径）、参数/flag（必填、默认、取值）、1–2 个示例；命令标题旁标访问级别 `[read]`/`[write]`/`[delete]`。
- **`schema` 子命令**（新增到通用命令）：`nacos-admin schema [command...]` 输出命令树元数据——名称、摘要、位置参数、flag、`access` 属性、对应 API 端点（章节号/方法/路径）、since 版本；默认 TOON，`--format json` 可选；不带参数输出全量命令树；纯本地元数据，不发请求。
- **access 属性**：由 operation 元数据推导——GET=read；DELETE 或 delete/offline/stop 类=delete；其余 POST/PUT=write；在 `--help` 与 `schema` 中展示；`delete` 类命令支持 `--dry-run`（已定）。
- **Agent 接入材料**：仓库内提供 `AGENTS.md` 片段（项目级使用约定）、OpenCode skill `skills/nacos-admin/SKILL.md`（何时用、常用命令、输出格式、错误处理、删除前先 `--dry-run`）、README（安装与快速上手）。
- **错误 hint**：常见错误附 `hint:`——缺必填参数给正确用法示例；403 提示检查 profile/auth 类型与权限；资源不存在提示对应 `list` 命令；`api` 路径越界提示只允许 `/v3/admin/*`；OIDC 模式下误用登录提示改用 `oidc`/`token`。
