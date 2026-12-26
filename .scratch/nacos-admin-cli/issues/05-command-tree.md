# 定命令树：哪些接口做成资源命令、怎么命名

Type: grilling
Status: resolved
Blocked by: 02

## 问题

基于接口清单（票 02），定出 `nacos-admin` 的资源命令树：

- 每个模块（Core、Naming、Config、MCP、A2A、Prompt、Skills、AgentSpec、Pipeline、AI 资源导入、Agent 管理）哪些高频操作升级为资源命令，哪些只走 `api` 逃生舱
- 命名规范：`config get` 还是 `config-get`、资源单复数、动作词表（list/get/create/update/delete/publish/...）、别名
- 全局 flags 与各命令自有 flags 的划分；命名空间 `--namespace` 的默认与覆盖方式
- 命令树深度与帮助文本结构

产物：命令树清单与命名规范，写入规格。

## Answer

**命名规则**：扁平顶层资源，资源 + 动词两级，资源名单数；主标识用位置参数（`config get <dataId> --group g`、`instance deregister <serviceName> <ip> <port>`），其余用 flag；命名空间走全局 `-n/--namespace`。CRUD 动词 `get/list/create/update/delete`；设置类子资源用 `X set`（`metadata set`、`labels set`、`biz-tags set`、`scope set`、`description set`）；多词动词 kebab-case（`batch-delete`、`force-publish`、`partial-update`、`upload-batch`、`upload-precheck`）。AI 资源统一生命周期动词：`draft create|update|delete`、`submit`、`publish`、`force-publish`、`redraft`、`online`、`offline`、`version list|get`、`delete`。A2A 模块命令名用 `agentcard`（不用 `a2a`）；导入模块命令名用 `import`。

**命令树（定稿）**：

```text
通用      api | profile | version | completion | help

namespace list | get <id> | create | update | delete <id> | exists <id>
plugin    list | get <type> <name> | enable <type> <name> | disable <type> <name> | config set
node      list | self
status    [cluster] | liveness | readiness

config    get <dataId> | list | search | publish | delete | batch-delete
          import <zip> | export | clone | listeners | metadata set
          history list | history get | history previous
          gray get | gray publish | gray delete

service   list | get <name> | create | update | delete <name> | subscribers <name>
instance  list <service> | get | register | deregister | update | partial-update
          update-metadata | delete-metadata
client    list | get <clientId>

mcp       list | get | create | update | delete | version list | version get
          draft create|update|delete | submit | publish | force-publish | redraft
          online | offline | labels set | enable | disable | scope set

agentcard list | get <agentName> | create | update | delete | version list

prompt    list | get <promptKey> | metadata get|set | description set | biz-tags set
          version list | version get | version download
          draft create|update|delete | submit | publish | force-publish | redraft
          online | offline | label bind|unbind | labels set | delete

skill     list | get <skillName> | delete | upload <zip> | upload-batch <zip> | upload-precheck <zip>
          version get | version download | draft create|update|delete
          submit | publish | force-publish | redraft | online | offline
          labels set | biz-tags set | scope set

agentspec list | get <name> | delete | upload <zip> | version get | version meta
          draft create|update|delete | submit | publish | force-publish | redraft
          online | offline | labels set | biz-tags set | scope set

pipeline  list | get <pipelineId>
import    sources | search | validate | execute

agent     list | get <agentName> | delete | metadata update | version list | version get
          runtime-endpoints | draft create|update|delete | submit | publish | force-publish
          redraft | online | offline | labels set | scope set
```

**长尾只走 `api` 逃生舱**（不做资源命令）：Core 的 raft（1.8）、日志级别（1.9）、loader 连接查看/均衡（1.1–1.4、1.10）、集群地址发现（1.7）、节点更新（1.12）、ID 生成器（1.11）；Naming 的开关（2.1–2.2）、指标（2.3）、日志（2.4）、客户端发布/订阅/负责服务器明细（2.7–2.11）、集群更新（2.12）、健康检查器（2.14）、选择器类型（2.29）、健康状态更新（2.13 不单列命令）；Config 的容量（3.16–3.17）、本地缓存刷新（3.18）、日志（3.19）、Derby（3.20–3.21）、客户端订阅信息与指标（3.22–3.24）、beta 灰度（3.7–3.8）；Pipeline 重复路径（9.3–9.4）。

**留给规格阶段的细节**：`config list` 对应 3.15（命名空间下配置数组），`config search` 对应 3.6（分页内容搜索）；Prompt 新旧接口（如 6.1 与 6.20）按 Swagger deprecated 标记与文档推荐路径取舍；Pipeline 9.1/9.2 与 9.3/9.4 以实测为准。
