# 定认证与 profile 配置模型

Type: grilling
Status: resolved
Blocked by: 01

## 问题

基于认证事实（票 01），定下配置与认证模型：

- profile 文件位置、格式（TOML/YAML/JSON）、字段结构；多 profile 切换方式
- 配置来源优先级（flags > 环境变量 > profile 文件）与具体环境变量命名
- 四种认证各自的配置字段与登录流程（无认证、用户名/密码、阿里云 MSE、OIDC/OAuth2）
- accessToken 缓存位置、有效期处理、并发与刷新策略
- 凭证安全：文件权限、密码是否允许写在命令行（安全提示）、是否支持从 stdin/env 读取

产物：配置模型与认证流程，写入规格。

## Answer

**配置文件**：每 profile 一个 YAML 文件 `~/.nacos-admin/<name>.yaml`；当前 profile 记在 `~/.nacos-admin/current`（单行名字，缺省 `default`）。`--config <path>` / `NACOS_ADMIN_CONFIG` 直接指定单个配置文件并忽略 profile 机制。切换：`--profile <name>` > `NACOS_ADMIN_PROFILE` > `current`；子命令只做 `profile list | show [name] | use <name>`（`show` 脱敏），创建/编辑由用户手写文件。

**Profile 字段**：

```yaml
server: http://127.0.0.1:8848/nacos   # scheme+host+port+contextPath 一体；缺 scheme 默认 http，缺 contextPath 默认 /nacos
namespace: public                      # 缺省 public
timeout: 30s                           # 可选
auth:
  type: nacos                          # none | nacos | aliyun | token | oidc，可省，按字段推断
  username: nacos
  password: ...
  # aliyun: accessKey, secretKey, securityToken（可选，STS 临时凭证）
  # token:  token
  # oidc:   issuer 或 tokenEndpoint, clientId, clientSecret, scope（默认 openid）
```

`auth.type` 推断：有 username/password → `nacos`；有 accessKey/secretKey → `aliyun`；有 token → `token`；有 issuer/clientId → `oidc`；否则 `none`。

**优先级**：flags > 环境变量（`NACOS_ADMIN_*`）> profile 文件 > 默认值。环境变量：`NACOS_ADMIN_SERVER`、`NACOS_ADMIN_NAMESPACE`、`NACOS_ADMIN_PROFILE`、`NACOS_ADMIN_CONFIG`、`NACOS_ADMIN_AUTH_TYPE`、`NACOS_ADMIN_USERNAME`、`NACOS_ADMIN_PASSWORD`、`NACOS_ADMIN_ACCESS_KEY`、`NACOS_ADMIN_SECRET_KEY`、`NACOS_ADMIN_SECURITY_TOKEN`、`NACOS_ADMIN_TOKEN`、`NACOS_ADMIN_OIDC_ISSUER`、`NACOS_ADMIN_OIDC_CLIENT_ID`、`NACOS_ADMIN_OIDC_CLIENT_SECRET`、`NACOS_ADMIN_OIDC_SCOPE`、`NACOS_ADMIN_TIMEOUT`。

**认证流程**（统一用请求头 `accessToken: <token>` 携带 Nacos/OIDC token，两插件均支持且与运维 API 文档一致）：
- `none`：不带头；收到 403 时提示实例可能开启了鉴权。
- `nacos`：`POST {server}/v3/auth/user/login`（form `username`/`password`）→ 扁平 JSON `accessToken`/`tokenTtl`；登录失败是 HTTP 403 纯文本，单独解析；插件不是 nacos/ldap 时登录返回 `code=23000`，提示改用 `oidc`/`token`。
- `aliyun`：不登录，每请求加 SPAS 签名头 `timeStamp`（Unix 毫秒）、`Spas-AccessKey`、`Spas-Signature = Base64(HMAC-SHA1(secretKey, signData))`，STS 时加 `Spas-SecurityToken`；`signData` 按 tenant/group 规则：`/cs/config*` 用 namespaceId+groupName，`/ai/*` 用 namespaceId（`public` 归一为空）+ `DEFAULT_GROUP`；其余 Admin 路径的签名 resource 规则未确认（MSE 闭源，规格标注待实测），不做 v4/region 签名。
- `token`：静态 accessToken 直接放 `accessToken` 头，不刷新。
- `oidc`：Client Credentials——由 `issuer` 发现 `/.well-known/openid-configuration` 取 token endpoint（或直接用 `tokenEndpoint`），form 提交 `grant_type=client_credentials`、`client_id`、`client_secret`、`scope`（默认 `openid`），取 `access_token`/`expires_in`，提前刷新（约剩余 10% 窗口，缺 `expires_in` 按 300 秒）。

**Token 缓存**：磁盘缓存 `$XDG_CACHE_HOME/nacos-admin/`（缺省 `~/.cache/nacos-admin/`），0600，文件名取 sha256(profile 名 + server + 认证身份)，只存 token 与过期时间；剩余 <60s 自动重登/刷新；请求返回 403 + `code=10001` 时强制重登/刷新并重试一次，仍失败则报错（权限不足也是 403，不无限重试）。`token` 类型不缓存。

**凭证安全**：profile 文件 0600 明文存储（不做自研加密）；文件权限过宽时 stderr 警告；支持环境变量与 `--password-stdin` / `--token-stdin`；`--password` 允许但 stderr 警告；错误输出与 `--dry-run` 中密码、token、secret、签名头一律脱敏。凭证类 flag 只开放 `--username`、`--password`、`--password-stdin`、`--token-stdin`；accessKey/secretKey 只走 env/profile；全局 flag：`--profile`、`--config`、`--server`、`-n/--namespace`、`--timeout`。
