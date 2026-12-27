# 11: Agent 可发现性收尾：`schema` + help 审计 + 接入文档

**What to build:** Agent 能通过机器可读的 `nacos-admin schema` 与高密度 `--help` 发现全部命令和参数，仓库附带 Agent 接入材料（AGENTS 片段、OpenCode skill、README）。

**Blocked by:** 05, 06, 07, 09, 10

**Status:** ready-for-agent

- [ ] `nacos-admin schema [command...]` 输出命令树元数据：名称、摘要、位置参数、flag、`access` 属性、对应 API 端点（章节号/方法/路径）、since 版本；默认 TOON、`--format json` 可选；不带参数输出全量命令树；纯本地元数据不发请求
- [ ] 所有资源命令的 `--help` 均含用法、对应接口、参数/flag（必填/默认/取值）、示例与 `[read]`/`[write]`/`[delete]` 标注，无遗漏
- [ ] `access` 属性按规则推导并展示：GET=read；DELETE 或 delete/offline/stop 类=delete；其余 POST/PUT=write
- [ ] 错误 hint 规则齐备：缺必填参数给正确用法示例；403 提示检查 profile/auth 类型与权限；资源不存在提示对应 `list` 命令；`api` 路径越界提示只允许 `/v3/admin/*`；OIDC 模式下误用登录提示改用 `oidc`/`token`
- [ ] `schema` 输出与 operation 元数据表交叉检查一致（测试覆盖）
- [ ] 仓库提供 `AGENTS.md` 片段（项目级使用约定）、OpenCode skill `skills/nacos-admin/SKILL.md`（何时用、常用命令、输出格式、错误处理、删除前先 `--dry-run`）、README（安装与快速上手）
- [ ] 新增测试全部通过，CI 绿
