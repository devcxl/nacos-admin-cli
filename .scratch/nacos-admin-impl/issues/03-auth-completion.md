# 03: 认证补全：aliyun SPAS + token + OIDC Client Credentials

**What to build:** 补齐其余三种认证方式，使五种 `auth.type` 全部端到端可用，并补齐 profile 字段、推断规则与测试。

**Blocked by:** 02

**Status:** ready-for-agent

- [ ] `auth.type: aliyun`：不登录，每个请求加 `timeStamp`（Unix 毫秒）、`Spas-AccessKey`、`Spas-Signature = Base64(HMAC-SHA1(secretKey, signData))`，配置了 `securityToken` 时加 `Spas-SecurityToken`；`signData` 按规则拼接：`/cs/config*` 用 namespaceId+groupName，`/ai/*` 用 namespaceId（`public` 归一为空）+`DEFAULT_GROUP`，其余路径按通用 tenant/group 规则并在规格/注释标注待实测
- [ ] `auth.type: token`：静态 accessToken 直接放 `accessToken` 头，不缓存不刷新
- [ ] `auth.type: oidc`：由 `issuer` 发现 `/.well-known/openid-configuration` 取 token endpoint（或直接用 `tokenEndpoint`），form 提交 `grant_type=client_credentials`、`client_id`、`client_secret`、`scope`（默认 `openid`），取 `access_token`/`expires_in`，提前刷新（约剩余 10% 窗口，缺 `expires_in` 按 300 秒），token 走磁盘缓存与 403 刷新重试一次
- [ ] `auth.type` 省略时按字段推断覆盖全部五类：username/password→nacos、accessKey/secretKey→aliyun、token→token、issuer/clientId→oidc、否则 none；OIDC 模式下误调登录的 `code=23000` 给出改用 `oidc`/`token` 的 hint
- [ ] profile 字段与 `NACOS_ADMIN_*` 环境变量覆盖 aliyun/token/oidc 所需字段
- [ ] httptest 假 MSE 服务与假 IdP 服务测试：签名正确性（含 public 归一化与 securityToken）、静态 token 头、OIDC 发现/换 token/缓存/提前刷新、403 刷新重试、错误与脱敏
