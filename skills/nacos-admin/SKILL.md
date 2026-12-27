---
name: nacos-admin
description: 使用 nacos-admin CLI 管理 Nacos 3.x 运维 API（/v3/admin/*）：命名空间、配置、服务/实例/客户端、插件/节点/状态、MCP、A2A AgentCard、Prompt、Skill、AgentSpec、Pipeline、AI 资源导入与 Agent。当用户要求查看或操作 Nacos 集群、发布/读取/删除配置、注册/注销实例、管理 AI 资源（skill/prompt/mcp/agent/agentspec），或需要调用 Nacos 3.x 管理接口时使用。
---

# nacos-admin

面向 Agent 的 Nacos 3.x 运维 API（`/v3/admin/*`，11 模块 195 端点）CLI。默认 TOON 输出、错误分类退出码、命令自带接口与访问级别元数据。

## 何时使用

- 需要查看 Nacos 集群状态、节点、插件、命名空间
- 需要发布、读取、搜索、导入导出、删除配置；查看历史与灰度配置
- 需要创建/查询/删除服务，注册/注销/更新实例，查询客户端
- 需要管理 MCP、A2A AgentCard、Prompt、Skill、AgentSpec、Agent 的生命周期与版本
- 需要调用尚未包装的长尾 `/v3/admin/*` 接口（用 `api` 逃生舱）

## 先发现，再调用

```bash
nacos-admin schema --format json            # 全量命令树：参数、flag、access、接口章节/方法/路径、since
nacos-admin schema config get --format json # 单命令元数据
nacos-admin <command> --help                # 用法 / 对应接口 / 位置参数 / 选项 / 示例 / [read|write|delete]
```

- 访问级别：`[read]` 安全查询；`[write]` 会修改状态；`[delete]` 破坏性（删除/下线/注销）。
- 删除、下线类命令执行前先加 `--dry-run`，检查输出的 `method`/`url`/`query`/`headers`（脱敏）/`body`，确认后去掉 `--dry-run` 执行。工具不弹交互确认。

## 常用命令

```bash
# 状态（公开端点，无需认证）
nacos-admin status
nacos-admin status liveness

# Core
nacos-admin namespace list
nacos-admin namespace get dev
nacos-admin namespace create --id dev --name dev --desc '开发环境'
nacos-admin plugin list
nacos-admin node list

# Config（主标识用位置参数，其余用 flag）
nacos-admin config get my-data --group DEFAULT_GROUP
nacos-admin config search --config-detail 'server.port' --all
nacos-admin config publish my-data --group DEFAULT_GROUP --content 'server.port=8080' --type properties
nacos-admin config export --data-id my-data --group DEFAULT_GROUP -o configs.zip
nacos-admin config import configs.zip --policy ABORT
nacos-admin config delete my-data --group DEFAULT_GROUP --dry-run

# Naming
nacos-admin service list
nacos-admin instance list my-service --group DEFAULT_GROUP
nacos-admin instance register my-service 10.0.0.1 8080 --group DEFAULT_GROUP
nacos-admin instance deregister my-service 10.0.0.1 8080 --group DEFAULT_GROUP --dry-run

# AI 资源统一生命周期（以 skill 为例）
nacos-admin skill list
nacos-admin skill draft create my-skill --based-on-version 1.0.0 --target-version 1.1.0
nacos-admin skill publish my-skill --version 1.1.0
nacos-admin skill online my-skill --version 1.1.0
nacos-admin skill version download my-skill --version 1.1.0 -o my-skill.zip
nacos-admin skill offline my-skill --version 1.1.0 --dry-run

# 长尾接口（仅 /v3/admin/*，容忍 /nacos 前缀）
nacos-admin api GET /v3/admin/core/namespace/list
nacos-admin api POST /v3/admin/ns/ops/switches -p entry=pushEnabled -p value=true
nacos-admin api POST /v3/admin/cs/config/clone -q namespaceId=public --json @clone.json
nacos-admin api POST /v3/admin/ai/skills/upload -F file=@skill.zip -p overwrite=true
```

## 输出

- 默认 `--format toon`；需要脚本解析用 `--format json`；人类阅读用 `--format table`（仅资源命令）。
- 只输出解包后的 `data`；`data` 为 null 时 stdout 为空。
- `--select a,b.c` 做点号路径投影（保留嵌套结构，不能与 `table` 同用）。
- 分页命令默认单页并保留 Page 结构（`totalCount`/`pageNumber`/`pagesAvailable`/`pageItems`）；`--all` 自动翻完并输出合并后的 `pageItems` 数组（与 `--page` 互斥）；`--page`/`--page-size` 控制单页。游标分页（`import search`）原样输出。
- 二进制下载（`config export`、`prompt version download`、`skill version download`）必须 `-o <file>`，成功后 stdout 只输出文件路径。
- API 要求 JSON 字符串的参数（`metadata`、`selector`、`labels`、`serverSignature`、`serverSpecification`、`callInterfaces`、`selectedItems` 等）的 flag 可传内联 JSON、`@file.json` 或 `-`（stdin），工具会校验并压缩为字符串。
- 长字段（配置内容、SKILL.md 等）不截断。

## 错误处理

- 失败时 stdout 为空，stderr 输出：
  - `error: <category>: <message>`（可带 `(http=... nacos_code=...)`）
  - 可选 `hint: ...`（修复建议，如缺参数示例、资源不存在时提示对应 `list` 命令、403 时提示检查 profile/auth 类型与权限）
- 退出码：`0` 成功；`1` 业务或服务端错误；`2` 用法与参数错误；`3` 鉴权与权限失败；`4` 网络与连接失败。
- 根据退出码与 `category` 决策：`usage` 修正命令；`auth` 检查 profile、凭证与权限（不要盲目重试）；`network` 检查 `--server` 与连通性；`business` 看服务端 message 与 hint。
- 需要排查请求时加 `--verbose`（stderr 输出脱敏后的请求摘要）；`--dry-run` 可在不发请求的情况下核对完整请求。

## 配置与认证

- Profile：`~/.nacos-admin/<name>.yaml`，当前 profile 记在 `~/.nacos-admin/current`；`--profile` > `NACOS_ADMIN_PROFILE` > `current`；`--config <path>` 直接指定单文件。
- 优先级：flags > `NACOS_ADMIN_*` 环境变量 > profile 文件 > 默认值。`--server`、`-n/--namespace`、`--timeout` 可临时覆盖。
- 认证类型：`none`、`nacos`（用户名/密码登录换 token 并缓存、403+`10001` 自动重登重试一次）、`aliyun`（AK/SK SPAS 签名，可选 `securityToken`）、`token`（静态 accessToken）、`oidc`（Client Credentials 自动换取并刷新）。
- 凭证不要直接写在命令行：用 profile、`--password-stdin`、`--token-stdin`，或 `NACOS_ADMIN_PASSWORD` 等环境变量。`--password` 会在 stderr 警告。
- `profile list | show [name] | use <name>` 管理 profile；`show` 输出凭证脱敏。

## 常见坑

- `config get` 等命令的 `--group` 是必填 flag（API 必填），别漏。
- `--format table` 不适用于 `api`、`schema`、`profile`；与 `--select` 也不能同时使用。
- `--all` 只用于编号分页命令（列表/搜索/历史/版本列表等），不能与 `--page` 同用。
- `api` 只允许 `/v3/admin/*`；登录接口 `/v3/auth/user/login` 不能通过 `api` 调用（由 `auth.type: nacos` 自动处理）。
- 资源不存在时先跑对应 `<resource> list` 找到正确标识；不要重复用同一个错误参数重试。
