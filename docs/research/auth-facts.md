# Nacos 3.x 运维 API 认证接入事实

- 调研日期：2026-12-27
- 版本基线：
  - 官方文档：nacos.io「最新版 3.3」（<https://nacos.io/docs/latest/manual/admin/admin-api/>、<https://nacos.io/docs/latest/manual/admin/auth/>、<https://nacos.io/docs/latest/manual/admin/oidc-auth/>）
  - Nacos 源码：`alibaba/nacos` `main` @ `6ba5e325fc51e7d3c2264e17b2ba108ebce6511e`（2026-12-25，`pom.xml` revision = `3.3.1`）
  - 官方 CLI：`nacos-group/nacos-cli` `main` @ `28574ce5631712916896039962788524af879844`（2026-11-23，最新 tag `v1.1.4`）
- 范围：面向 `nacos-admin` 对接 `/v3/admin/*` 的四种认证方式（无认证、Nacos 用户名/密码、阿里云 MSE AK/SK、OIDC/OAuth2）。只记录查证到的事实与推断，未做运行态抓包。

## 0. 一句话结论

| 认证方式 | 凭证获取 | 请求携带方式 | 有效期/刷新 | 鉴权失败 |
| --- | --- | --- | --- | --- |
| 无认证 | 无 | 不带头 | — | 服务端关闭 Admin 鉴权时不校验；开启时无凭证返回 403 |
| Nacos 用户名/密码 | `POST /nacos/v3/auth/user/login`（form: `username`、`password`） | `accessToken: <token>` 或 `Authorization: Bearer <token>`（header 或 query/form 参数均可） | 默认 18000 秒，JWT；无 refresh 端点，到期前重新登录 | 登录失败：HTTP 403 纯文本；Admin 请求失败：HTTP 403 + `code=10001` |
| 阿里云 MSE AK/SK | 无登录交换；直接用 AK/SK 对每个请求做 SPAS 签名（STS 时额外带 `Spas-SecurityToken`） | `timeStamp`（Unix 毫秒）+ `Spas-AccessKey` + `Spas-Signature`（+ 可选 `Spas-SecurityToken`） | 静态 AK 长期有效；STS 临时凭证由客户端提前刷新 | 服务端由阿里云 MSE 闭源实现，错误码/响应体未公开 |
| OIDC/OAuth2 | 从 IdP 获取 JWT：浏览器授权码流程（控制台 SSO）、Client Credentials（SDK/CLI 推荐）、或直接粘贴已有 token | `Authorization: Bearer <token>` 或 `accessToken: <token>` | 由 IdP `exp` 决定；Nacos 不签发也不刷新 OIDC token | Admin 请求失败：HTTP 403 + `code=10001` |

## 1. 通用：Admin API 的鉴权入口与开关

### 1.1 路径与过滤器（已确认）

- 运维 API 统一路径：`[$nacos.server.contextPath]/v3/admin/[module]/[subPath]...`，默认 contextPath `/nacos`。来源：<https://nacos.io/docs/latest/manual/admin/admin-api/>（0.2 节）。
- 文档说明「使用默认鉴权插件时，先按配置访问凭据登录，将响应中的 `accessToken` 保存到 `NACOS_ACCESS_TOKEN` 环境变量……通过 `accessToken` 请求头携带 token；请求头要求适用于所有受保护接口」。来源：同上，0.3 节。
- 源码：`/v3/admin/*` 控制器使用 `@Secured(apiType = ApiType.ADMIN_API)`；`AuthAdminFilter` 只处理 `ADMIN_API`，`AuthFilter` 处理其他范围。见
  - `core/src/main/java/com/alibaba/nacos/core/auth/AuthAdminFilter.java`
  - `specs/en/http-api/authorization-spec.md` 第 2 节
  - 链接：<https://github.com/alibaba/nacos/blob/6ba5e325fc51e7d3c2264e17b2ba108ebce6511e/core/src/main/java/com/alibaba/nacos/core/auth/AuthAdminFilter.java>

### 1.2 鉴权开关（已确认）

Nacos 3.3 中三个范围开关互相独立，缺省值均为 `true`：

| 配置项 / 环境变量 | 3.3 缺省值 | 作用范围 |
| --- | --- | --- |
| `nacos.core.auth.enabled` / `NACOS_AUTH_ENABLE` | `true` | Client / Open API（SDK、Client HTTP、gRPC） |
| `nacos.core.auth.admin.enabled` / `NACOS_AUTH_ADMIN_ENABLE` | `true` | Admin API（`/v3/admin/*` 及标记 `ADMIN_API` 的插件端点） |
| `nacos.core.auth.console.enabled` / `NACOS_AUTH_CONSOLE_ENABLE` | `true` | Console API 与默认控制台登录 |

- 来源：<https://nacos.io/docs/latest/manual/admin/auth/>（核心配置、开启或临时关闭鉴权范围、升级注意事项）。
- 源码默认值：`core/src/main/java/com/alibaba/nacos/core/auth/NacosServerAdminAuthConfig.java` 中 `EnvUtil.getProperty(NACOS_CORE_AUTH_ADMIN_ENABLED, Boolean.class, true)`。
- 鉴权插件选择：`nacos.plugin.auth.type`（`nacos` 默认 / `ldap` / `oidc` / 自定义），历史 alias `nacos.core.auth.system.type`。
- 升级注意：从 3.0.x–3.2.x 升到 3.3.x 时，缺少 `nacos.core.auth.enabled` 的配置会从「Client API 鉴权关闭」变为「开启」；Admin/Console 开关不随 Client 开关联动。

### 1.3 身份信息提取（已确认）

- `HttpIdentityContextBuilder` 按当前鉴权插件声明的 `identityNames()` 从 **请求头（大小写不敏感）** 和 **请求参数** 提取身份信息。来源：`auth/src/main/java/com/alibaba/nacos/auth/context/HttpIdentityContextBuilder.java`。
- 默认 `nacos`/`ldap` 插件声明：`Authorization`、`accessToken`、`username`、`password`。来源：`plugin-default-impl/nacos-default-auth-plugin/src/main/java/com/alibaba/nacos/plugin/auth/impl/AbstractNacosAuthPluginService.java`（`IDENTITY_NAMES`）。
- OIDC 插件声明：`Authorization`、`accessToken`。来源：`plugin-default-impl/nacos-oidc-auth-plugin/src/main/java/com/alibaba/nacos/plugin/auth/impl/oidc/OidcAuthPluginService.java`。
- 两种插件都优先取 `Authorization: Bearer <token>`，否则取 `accessToken`（header 或参数）。
- 默认插件还接受直接用 `username`/`password` 作为请求参数认证（`AbstractNacosAuthPluginService.validateUser`），但运维 API 文档统一推荐先登录拿 token；CLI 不应依赖直传密码参数。

### 1.4 失败语义（已确认 + 标注）

- 过滤器层：`validateIdentity`/`validateAuthority` 失败抛 `AccessException`，`AbstractWebAuthFilter.writeAccessDeniedResponse` 统一返回 **HTTP 403**，响应体为 `Result.failure(ErrorCode.ACCESS_DENIED, message)`，即 `{"code":10001,"message":"Code: <插件错误码>, Message: <插件消息>.","data":null}`（`AccessException.format()` 格式）。没有 `@ProtocolAuthError` 注解的接口（当前 Admin API 未见使用）都走这个分支。
  - 源码：`core/src/main/java/com/alibaba/nacos/core/auth/AbstractWebAuthFilter.java`、`plugin/auth/src/main/java/com/alibaba/nacos/plugin/auth/api/AuthResult.java`、`api/src/main/java/com/alibaba/nacos/api/model/v2/ErrorCode.java`（`ACCESS_DENIED(10001)`）。
  - 规范：`specs/en/auth/default-auth-plugin-spec.md`（"failed identity or authority results are converted to an ACCESS_DENIED response with HTTP 403"）、`specs/en/http-api/response-error-spec.md`（`AccessException` → 403，`ACCESS_DENIED`）。
- 插件内部虽然给 `AuthResult` 填了 401/403 错误码，但 HTTP 层不区分「未认证」和「无权限」，都落成 403 + `code=10001`；`message` 里带插件原始码（如 `Code: 401, Message: ...` 或 `Code: 403, Message: ...`）。
- 文档中的成功返回体为 `{"code":0,"message":"success","data":...}`；失败时以 HTTP 状态 + `Result.code` 共同判断，不能只看 `code`。
- 公开端点（无需身份）：`GET /v3/admin/core/state`、`GET /v3/admin/core/state/liveness`、`GET /v3/admin/core/state/readiness` 等，来源：`specs/en/http-api/authorization-spec.md` 第 4 节。

## 2. 无认证

- 对应场景：Nacos 未开启 Admin API 鉴权（`nacos.core.auth.admin.enabled=false`，或整体未启用鉴权）。此时 `AuthAdminFilter.isAuthEnabled()` 为 false，过滤器直接放行；公开端点本来就不校验。
- 客户端行为：不发送任何认证头即可。
- 注意：3.3 缺省开启 Admin 鉴权，因此「无认证」只对显式关闭开关的实例有效；对开启鉴权的实例，无凭证请求会返回 1.4 所述的 403。
- 来源：`NacosServerAdminAuthConfig.java`、`AbstractWebAuthFilter.java`（`if (!isAuthEnabled()) chain.doFilter(...)`）、<https://nacos.io/docs/latest/manual/admin/auth/>。

## 3. Nacos 用户名/密码

### 3.1 登录端点（已确认）

- `POST {scheme}://{host}:{port}/nacos/v3/auth/user/login`
- 请求体：`application/x-www-form-urlencoded`，参数 `username`、`password`（`@RequestParam`）。`/v3/auth/user/login` 属于 `USER_PATH = "/v3/auth/user"`，登录接口本身公开（无 `@Secured`）。
- 成功响应（HTTP 200，**扁平 JSON，不包在 `Result` 里**）：

```json
{
  "accessToken": "eyJhbGciOiJIUzI1NiJ9...",
  "tokenTtl": 18000,
  "globalAdmin": true,
  "username": "nacos"
}
```

- 同时响应头带 `Authorization: Bearer <token>`。
- 官方文档示例：<https://nacos.io/docs/latest/manual/admin/auth/>（"客户端和 OpenAPI 如何携带身份"）。
- 源码：`plugin-default-impl/nacos-default-auth-plugin/src/main/java/com/alibaba/nacos/plugin/auth/impl/controller/v3/UserControllerV3.java`（`login` 方法，约 300 行）；规范：`specs/en/auth/default-auth-plugin-spec.md`（"Login Response Compatibility" 明确该扁平结构是兼容契约）。
- 旧版兼容端点 `POST /nacos/v1/auth/login` 仍存在（`UserController.java`，标注 alternatives 为 v3），新工具只用 v3 即可。
- 鉴权类型不是 `nacos`/`ldap`（例如 `oidc`）时，该端点返回 `Result.failure(23000, "Current Nacos auth plugin type is not `nacos` or `nacos-ldap`, don't support login API.", null)`（`ErrorCode.ILLEGAL_STATE = 23000`）。代码直接返回 `Result` 对象，推断 HTTP 状态为 200，需以业务 `code=23000` 判断（未运行验证）。

### 3.2 登录失败（已确认）

- 用户名不存在、密码错误、空凭证统一返回 **HTTP 403**，响应体为纯文本：`User not found! Please check user exist or password is right!`（不是 JSON）。
- 源码：`UserControllerV3.login` 捕获 `AccessException` 后 `ResponseEntity.status(HttpStatus.FORBIDDEN).body(AuthConstants.INVALID_CREDENTIALS_MESSAGE)`；规范 `default-auth-plugin-spec.md` 要求同状态同文案，不泄露用户名是否存在。

### 3.3 token 形态、有效期与刷新（已确认）

- token 是 Nacos 自签 JWT（payload `sub`=用户名、`exp`=签发时间+有效期；按密钥长度选 HS256/384/512，密钥为 `nacos.plugin.auth.nacos.token.secret.key` 的 Base64 解码值，解码后至少 32 字节）。源码：`plugin-default-impl/nacos-default-auth-plugin/src/main/java/com/alibaba/nacos/plugin/auth/impl/jwt/NacosJwtParser.java`、`.../token/impl/JwtTokenManager.java`。
- 有效期：`nacos.plugin.auth.nacos.token.expire.seconds`，默认 `18000` 秒（5 小时），支持运行时刷新；`tokenTtl` 是本次登录响应时的剩余秒数。来源：<https://nacos.io/docs/latest/manual/admin/auth/>（核心配置表）。
- **没有 refresh 端点**。到期前重新调用登录端点即可；Nacos Java 客户端（`NacosClientAuthServiceImpl`）的做法是记录过期时间并在过期前重新登录。开启 `nacos.plugin.auth.nacos.token.cache.enable=true` 时，登录接口在缓存 token 接近过期时会重新签发。
- 权限缓存：`nacos.plugin.auth.nacos.caching.enabled` 默认 true，权限变更可能有约 15 秒延迟（文档）。

### 3.4 在 Admin API 中携带（已确认）

- 运维 API 文档示例：`curl -H "accessToken: ${NACOS_ACCESS_TOKEN}" ... 'http://127.0.0.1:8848/nacos/v3/admin/...'`。
- 源码同时接受 `Authorization: Bearer <token>`（优先）和 `accessToken`（header 或 query/form 参数）。来源：`AbstractNacosAuthPluginService.resolveToken`、`HttpIdentityContextBuilder`。
- 推荐 CLI 使用 `accessToken: <token>` 头（与官方运维 API 文档一致），或 `Authorization: Bearer <token>`（与官方 nacos-cli 的 nacos 认证一致，见 4.4）。

### 3.5 首次管理员初始化（已确认）

- 自 2.4.0 起不内置默认管理员密码；首次启用默认 Nacos 鉴权后需初始化：`POST /nacos/v3/auth/user/admin`，参数 `password`（为空则生成随机密码），返回 `{"username":"nacos","password":"..."}`。该端点只在尚无全局管理员时开放。来源：<https://nacos.io/docs/latest/manual/admin/auth/>（初始化管理员密码）；源码 `UserControllerV3.createAdminUser`。

## 4. 阿里云 MSE AK/SK

### 4.1 服务端归属（已确认）

- 开源 Nacos 仓库**没有**服务端的阿里云 RAM/SPAS 鉴权插件实现。规范明确：开源代码只内置 Java 客户端的 `RamClientAuthServiceImpl`，生产环境服务端 RAM 鉴权由阿里云 MSE 在 MSE Nacos 实例中提供，验签实现闭源。来源：`specs/en/auth/ram-auth-plugin-spec.md`（Scope、Server Contract、Pending Issues）<https://github.com/alibaba/nacos/blob/6ba5e325fc51e7d3c2264e17b2ba108ebce6511e/specs/en/auth/ram-auth-plugin-spec.md>。
- 开源 Nacos 鉴权插件文档也描述了客户端阿里云鉴权实现（accessKey/secretKey 自动生成签名并注入请求头）。来源：<https://nacos.io/docs/v3.1/plugin/auth-plugin/>（客户端插件章节）。

### 4.2 客户端签名契约（已确认）

- 不是「先换 token」模式：每个请求用 AK/SK 现场计算签名。
- 配置/配置中心类（`SignType.CONFIG`）与 AI 资源类（`SignType.AI`）请求头：

| 头 | 值 |
| --- | --- |
| `timeStamp` / `Timestamp` | 当前 Unix 毫秒时间戳字符串（header 名大小写不敏感） |
| `Spas-AccessKey` | AccessKey ID |
| `Spas-Signature` | `Base64(HMAC-SHA1(secretKey, signData))` |
| `Spas-SecurityToken` | 可选，仅 STS 临时凭证时携带 |
| `signatureVersion` | 可选，配置了 `signatureRegionId` 时为 `v4` |

- `signData` 规则（开源 Java 客户端 `SpasAdapter` + 官方 nacos-cli `getSignData` 一致）：
  - tenant（namespaceId）和 group 都非空：`tenant + "+" + group + "+" + timeStamp`
  - 仅 tenant 非空、group 为空：`tenant + "+" + timeStamp`
  - 仅 group 非空、tenant 为空：`group + "+" + timeStamp`
  - 都为空：`timeStamp`
- `public` 命名空间在签名时按空 tenant 处理（nacos-cli 显式把 `"public"` 归一化为 `""`；Java 客户端传空 namespace 时同样）。
- 源码：
  - `client-basic/src/main/java/com/alibaba/nacos/client/auth/ram/utils/SpasAdapter.java`（HmacSHA1 + Base64）
  - `client-basic/src/main/java/com/alibaba/nacos/client/auth/ram/injector/ConfigResourceInjector.java`、`AiResourceInjector.java`（头名、resource 拼接、STS 覆盖、v4 切换）
  - 规范 `specs/en/auth/ram-auth-plugin-spec.md`（Identity Injection 表）
- 可选 v4：配置 `regionId`（`signatureRegionId`）时，Java 客户端用 `CalculateV4SigningKeyUtil.finalSigningKeyStringWithDefaultInfo(secretKey, regionId)` 派生签名密钥，并加 `signatureVersion=v4`。即 region 只在 v4 签名时需要，不是基础接入必填项。
- Naming 模块用另一组头（`ak`/`signature`/`data`），与 Admin API 无关，不展开。
- 规范同时指出：RAM auth 面向机器对机器访问；管理操作应走 Maintainer SDK 或 Admin API。开源规范只定义了 CONFIG/NAMING/AI/LOCK 四类资源注入，**未定义 `/v3/admin/*` 的 SPAS 签名 resource 规则**（见第 8 节未知项）。

### 4.3 阿里云 MSE 侧事实（已确认）

- MSE Nacos 开启鉴权用参数 `ConfigAuthEnabled` / `NamingAuthEnabled`（分模块开关，重启生效）；开启 RAM 鉴权后，MSE 不支持传统 Nacos `username`/`password` 认证，二者互斥；官方文档推荐用 RAM 用户的 AccessKey ID + AccessKey Secret 配置客户端。来源：<https://help.aliyun.com/zh/mse/user-guide/access-authentication-by-nacos>（2026-12-09 更新版）。
- MSE 提供 7 种客户端凭证获取方式（ECS RAM 角色、OIDC Role ARN、STS Token、Credentials URI、RAM Role ARN、AccessKey、自动轮转 AccessKey）；它们最终都解析成 AK/SK（+ 可选 SecurityToken）再走同一套 Nacos 鉴权字段。来源：同上；`specs/en/auth/ram-auth-plugin-spec.md`（MSE Client Extension）。
- 阿里云 AI Registry（MSE）的 Nacos CLI 文档给出的 `aliyun` 配置只需 `host`、`port`、`authType: aliyun`、`accessKey`、`secretKey`、`namespace`；私网访问要求 AK/SK，公网需把出口 IP 加入白名单。来源：<https://help.aliyun.com/en/mse/user-guide/nacos-cli-access-ai-registry-login-credential-configuration-guide>。
- 由此：**接入 MSE 需要的是 MSE 实例的访问地址（host/port/scheme）+ AK/SK + namespace；不需要额外的 region 或 instanceId 参数**（region 只在 Java 客户端可选的 v4 签名中作为 `signatureRegionId` 出现；instance 由 host 体现）。

### 4.4 官方 nacos-cli 的实现（已确认，源码 @ 28574ce）

- 支持的 `authType`（`internal/config/config.go` `NormalizeAuthType`）：`none`、`token`、`nacos`、`aliyun`、`sts-hiclaw`、`sts-agentteams`（`sts-url` 归一化为 `sts-hiclaw`）。文档只列出前四类中的 `none`/`nacos`/`aliyun`/`sts-hiclaw`，代码里另有 `token` 和 `sts-agentteams`。
- 认证类型自动推断顺序（`internal/client/nacos_client.go` `NewNacosClient`）：未显式指定时，`stsURL+stsAuthToken` → `sts-hiclaw`；`accessKey+secretKey` → `aliyun`；`username+password` → `nacos`；否则 `none`。
- `aliyun` 实现要点（`internal/client/nacos_client.go`）：
  - 不做登录、不发 token 请求。
  - `NewAuthedRequest` 和 `setSpasHeaders` 给请求加 `timeStamp`（Unix 毫秒）、`Spas-AccessKey`、`Spas-Signature = Base64(HMAC-SHA1(secretKey, signData))`；`signData` 按 4.2 规则拼接。
  - AI 资源接口（`/nacos/v3/admin/ai/skills*`、`/nacos/v3/admin/ai/agentspecs*`）：tenant 固定取 `namespaceId`（`public` 归一化为空），group 固定为 `DEFAULT_GROUP`，即 `signData = tenant + "+DEFAULT_GROUP+" + ts`（public 时 `"+DEFAULT_GROUP+"` 前为空串）。
  - 配置接口（`/nacos/v3/admin/cs/config*`）：tenant=namespaceId，group=groupName。
  - 无 `signatureVersion`、无 region 参数。
- `sts-hiclaw` / `sts-agentteams`：通过环境变量 `HICLAW_CONTROLLER_URL` + `HICLAW_AUTH_TOKEN_FILE`（或 `AGENTTEAMS_CONTROLLER_URL` + `AGENTTEAMS_AUTH_TOKEN_FILE`）读取控制器地址与 Bearer token，向 `{controller}/api/v1/credentials/sts` 发 `POST`（`Authorization: Bearer <token>`，可选 `X-HiClaw-Cluster-ID` / `X-AgentTeams-Cluster-ID`），响应字段 `access_key_id`、`access_key_secret`、`security_token`、`expiration`/`expires_in_sec`；提前 30 秒刷新，请求返回 401/403 时强制刷新并重试一次。这是 Hiclaw/AgentTeams 专有控制器协议，不是标准 MSE 接口。
- `token` 类型：直接把静态 token 放进 `Authorization: Bearer <token>`，适用于直接粘贴 OIDC/IdP token。
- `nacos` 类型：先 `POST /nacos/v3/auth/user/login`（form），失败再回退 `/nacos/v1/auth/login`；解析 `accessToken` 与 `tokenTtl`；请求时带 `Authorization: Bearer <token>`（`NewAuthedRequest`、配置接口的 resty 请求）；`EnsureTokenValid` 在过期前 5 秒重新登录。
- 凭证存储：profile 文件 `~/.nacos-cli/<profile>.conf`（YAML，camelCase 字段 `host`/`port`/`scheme`/`authType`/`username`/`password`/`accessKey`/`secretKey`/`securityToken`/`token`/`namespace`）；敏感字段 AES-256-GCM 加密，本地密钥 `~/.nacos-cli/key`（0600）。
- 链接：<https://github.com/nacos-group/nacos-cli/blob/28574ce5631712916896039962788524af879844/internal/client/nacos_client.go>、<https://github.com/nacos-group/nacos-cli/blob/28574ce5631712916896039962788524af879844/internal/config/config.go>、<https://github.com/nacos-group/nacos-cli/blob/28574ce5631712916896039962788524af879844/cmd/root.go>。

## 5. OIDC/OAuth2

### 5.1 服务端前提（已确认）

- Nacos 3.2.0+ 内置 `oidc` 鉴权插件（`nacos.plugin.auth.type=oidc`），基于 OIDC 1.0 / OAuth2，支持任何暴露 `/.well-known/openid-configuration` 的 IdP（已验证 Keycloak ≥18、Okta、Auth0、Azure AD/Entra ID）。来源：<https://nacos.io/docs/latest/manual/admin/oidc-auth/>（版本要求、支持的身份提供商）。
- 必填配置：`issuer-uri`、`client-id`、`client-secret`（浏览器登录用）、`scope`；另有 `username-claim`（默认 `preferred_username`）、`roles-claim`（默认 `roles`）、`admin-role`（默认 `nacos-admin`）、`strict-audience-validation`（默认 true）、`strict-nonce-validation`（默认 true）、`authorization-endpoint`（默认空）。来源：<https://nacos.io/docs/latest/manual/admin/oidc-auth/>（3.3/3.4 节）；`specs/en/auth/oidc-auth-plugin-spec.md`。
- 即使启用 OIDC，`nacos.core.auth.server.identity.key/value` 与 `nacos.plugin.auth.nacos.token.secret.key` 仍必填（集群内部通信仍用 Nacos 自有 JWT）。

### 5.2 token 从哪来（已确认）

1. **浏览器授权码流程（控制台 SSO）**：
   - `GET /nacos/v1/auth/oidc/login` → 302 到 IdP 授权页；
   - IdP 回调 `GET /nacos/v1/auth/oidc/callback?code=...&state=...`，Nacos 校验 state/nonce、用授权码换 `access_token`/`id_token`、JWKS 验签；
   - 成功后在响应里设置两个 60 秒短命 Cookie：`accessToken`、`username`，前端读取并同步到 localStorage 后清除；浏览器跳回控制台 `#/`。
   - 另有 `GET/POST /nacos/v1/auth/oidc/logout`、`GET /nacos/v1/auth/oidc/config`。
   - 源码：`plugin-default-impl/nacos-oidc-auth-plugin/src/main/java/com/alibaba/nacos/plugin/auth/impl/oidc/controller/OidcLoginController.java`；规范 `specs/en/auth/oidc-auth-plugin-spec.md`（Browser Login Flow）。
2. **OAuth2 Client Credentials（服务到服务，CLI 推荐）**：
   - 与 Nacos Java SDK `OidcClientAuthServiceImpl` 相同：向 IdP token endpoint `POST`（`application/x-www-form-urlencoded`，`grant_type=client_credentials`、`client_id`、`client_secret`、`scope`，默认 `openid`）；endpoint 可由 `{issuer-uri}/.well-known/openid-configuration` 发现，或直接配置 `token-endpoint`。
   - 响应取 `access_token`、`expires_in`；客户端在过期前（约剩余 6.7%–10% 窗口，响应缺 `expires_in` 时按 300 秒）重新向 IdP 申请；没有 refresh token。
   - 拿到后同时注入 `Authorization: Bearer <token>` 和 `accessToken`。
   - 源码：`client-basic/src/main/java/com/alibaba/nacos/client/auth/oidc/OidcClientAuthServiceImpl.java`、`OidcTokenHolder.java`、`OidcClientContext.java`；文档 <https://nacos.io/docs/latest/manual/admin/oidc-auth/>（3.5 节）。
3. **直接粘贴已有 token**：任意从 IdP 获得的 JWT（例如 `curl` 或 IdP 控制台/CLI 获取），只要通过 Nacos 的验签与 claims 校验即可。
4. **设备码（Device Authorization Grant）**：Nacos 服务端和官方 nacos-cli **都没有**设备码端点或设备码登录实现（源码中无 `device_authorization`/`device_code` 相关实现；`OidcLoginController` 只有 login/callback/logout/config）。若 IdP 自身支持设备码，CLI 可以自行向 IdP 走设备码拿 access token，再作为 Bearer token 使用（推断可行，前提是 token 通过 5.3 校验）。

### 5.3 怎么传给 Admin API 与校验规则（已确认）

- 携带方式：`Authorization: Bearer <token>` 或 `accessToken: <token>`（header 或参数）。来源：`OidcAuthPluginService.identityNames()`、`OidcAuthenticationManager.authenticate(IdentityContext)`。
- 校验（`JwtTokenValidator`）：
  - 仅支持非对称 JWS：RS256/384/512、ES256/384/512、PS256/384/512；通过 JWKS 验签，签名失败会刷新 JWKS 重试一次。
  - 必须包含 `sub`、`iss`、`exp`、`iat`；校验过期、`nbf`；issuer 需匹配 `issuer-uri`（忽略末尾斜杠差异）。
  - audience 校验：配置了 `client-id` 时，若 token 的 `aud` 不含 `client-id` 且 `azp` 不等于 `client-id`，在 `strict-audience-validation=true`（默认）下拒绝。
  - 没有 token 或校验失败 → `AccessException` → HTTP 403 + `code=10001`（1.4 节）。
- 用户与权限映射（`OidcUserMapper` / `JwtTokenValidator`）：
  - 用户名取 `username-claim`（默认 `preferred_username`），回退 `email`、`sub`；
  - 角色取 `roles-claim`（默认 `roles`），也兼容 Keycloak 风格 `realm_access.roles`、`resource_access.{client-id}.roles`、`groups`；
  - 含 `admin-role`（默认 `nacos-admin`）即全局管理员；
  - 非管理员授权：配置了 `authorization-endpoint` 时调用外部授权接口；**为空时当前实现默认放行非管理员**（文档明确提示的安全注意点）。
- Nacos 不签发 OIDC token；`/v3/auth/user/login` 在 OIDC 模式下不可用（返回 `code=23000`）。
- 来源：<https://nacos.io/docs/latest/manual/admin/oidc-auth/>；`specs/en/auth/oidc-auth-plugin-spec.md`；源码路径 `plugin-default-impl/nacos-oidc-auth-plugin/.../token/JwtTokenValidator.java`、`.../authenticate/OidcAuthenticationManager.java`、`.../identity/OidcUserMapper.java`。

### 5.4 CLI 可行路径（结论 + 推断）

| 路径 | 可行性 | 说明 |
| --- | --- | --- |
| 粘贴 token（`Authorization: Bearer` / `accessToken`） | 已确认可行 | 官方 nacos-cli 的 `authType: token` 即此路径；OIDC 服务端只校验 JWT |
| Client Credentials（issuer + client-id + client-secret [+ scope/token-endpoint]） | 已确认（Java SDK 同款流程） | CLI 直接向 IdP token endpoint 申请并缓存/提前刷新；需 IdP 侧为该 client 配置对应 scope/角色，且 token 的 `aud`/`azp` 满足 Nacos 的 client-id 校验 |
| 浏览器授权码（CLI 起本地回调或调用 Nacos `/v1/auth/oidc/login`） | 推断可行但无现成 CLI 实现 | Nacos 回调地址固定为 `{nacos}/v1/auth/oidc/callback`，且成功结果是写 Cookie 后跳控制台；CLI 若走 Nacos 登录需抓 Cookie 或自己作为 OAuth client 向 IdP 注册独立 redirect_uri。官方 nacos-cli 未实现 |
| 设备码 | 服务端/官方 CLI 均无 | 只能在 CLI 侧自行对接 IdP 设备码端点，拿到的 token 仍须过 Nacos 校验 |

## 6. 四种方式对 `nacos-admin` 的接入要点（建议）

- 认证抽象：`none`（不带头）、`nacos`（登录换 token + 过期前重登）、`aliyun`（每请求 SPAS 签名，可选 STS）、`oidc`（粘贴 token 或 client credentials；可选浏览器流程）。
- 统一请求头选择：Nacos/OIDC 用 `accessToken: <token>`（官方 Admin API 文档写法）或 `Authorization: Bearer <token>`（官方 CLI/Java SDK 写法）；`aliyun` 用 SPAS 头。注意两者不要混用：OIDC 模式下 `accessToken` 头也会被当作 OIDC token 校验。
- 错误处理：HTTP 403 且响应体 `code=10001` 时，从 `message` 提取原因；登录接口失败是 403 纯文本，需要单独解析；不要把 403 当作「token 过期」唯一信号，权限不足也是 403。只有 `code=0` 才是业务成功。
- `nacos` 登录失败（403 纯文本）与 `oidc` 模式下误调登录（200 + `code=23000`）要区分提示。
- 无认证模式需要用户显式选择；3.3 默认开启 Admin 鉴权。
- 阿里云方式不需要 region/instanceId 字段；需要 host/port/scheme + accessKey/secretKey + namespace（签名用）。STS 作为可选扩展。
- OIDC 需要保存 issuer-uri（发现 token endpoint/JWKS）、client-id、client-secret、scope（可选 token-endpoint）；或仅保存静态 token。

## 7. 已确认 / 推断 / 未知

### 已确认（有文档或源码出处）

- `/v3/admin/*` 由 `AuthAdminFilter` 处理，开关 `nacos.core.auth.admin.enabled` 在 3.3 默认 `true`，与 `nacos.core.auth.enabled`、`console.enabled` 独立。
- 默认鉴权插件接受 `Authorization: Bearer <token>`、`accessToken`（header/参数）、`username`/`password`；OIDC 插件接受前两者。
- `/v3/auth/user/login` 表单参数 `username`/`password`，返回扁平 JSON `accessToken`/`tokenTtl`/`globalAdmin`/`username` 且带 `Authorization` 响应头；默认 TTL 18000 秒；无 refresh 端点；登录失败 403 纯文本。
- Admin API 鉴权/授权失败统一 HTTP 403 + `{"code":10001,...}`；成功 `code=0`。
- 开源 Nacos 无服务端阿里云 RAM 鉴权实现；客户端 SPAS 签名头与 `signData` 规则；官方 nacos-cli 的 `aliyun` 是每请求 HMAC-SHA1 签名，不换 token，AI 资源接口用 `tenant + "+DEFAULT_GROUP+" + ts`；另有 `sts-hiclaw`/`sts-agentteams` 专有 STS 与 `token` 静态 Bearer 类型。
- OIDC 插件 3.2.0+ 提供，token 来自 IdP，通过 Bearer/accessToken 传给 Admin API；JWKS 验签、claims/audience/issuer 校验；浏览器登录走 `/v1/auth/oidc/*`；Java SDK 用 Client Credentials；无设备码流程。

### 推断（有代码依据但未运行验证）

- OIDC 模式下调用 `/v3/auth/user/login` 返回 HTTP 200 + `code=23000`（控制器直接返回 `Result` 对象）。
- 使用 IdP Client Credentials 获取的 access token 只要 `aud`/`azp` 匹配 Nacos 配置的 `client-id`、包含管理员角色 claim，即可访问 `/v3/admin/*`（Java SDK 文档如此设计；未针对具体 IdP 实测）。
- 官方 nacos-cli 对 MSE AI 资源接口的 SPAS 签名方式可同样用于 MSE 的 `/v3/admin/*`（nacos-cli 本身即调用 `/v3/admin/ai/skills*`、`/v3/admin/ai/agentspecs*`，但未在 MSE 实例上复测）。

### 未知 / 待验证

- 阿里云 MSE 服务端对 `/v3/admin/*` 的 SPAS 验签细节：Admin API 的 resource 字符串如何构成（开源规范只定义 CONFIG/NAMING/AI/LOCK 四类注入）、时间戳容忍窗口、`signatureVersion=v4` 在 Admin API 上是否必需、鉴权失败的 HTTP 状态与响应体（MSE 闭源）。
- MSE 3.x 实例的 `/v3/admin/*` 是否受 `ConfigAuthEnabled`/`NamingAuthEnabled` 或 3.x 新开关控制、与 RAM 鉴权的确切关系。
- 各 IdP 在 Client Credentials 场景下 token 的 `aud`/`azp`/roles claim 形态差异，及 Nacos 默认 `strict-audience-validation=true` 下是否需要为 Nacos 单独配置 audience mapper（需实测）。
- 3.0.x–3.2.x 中 `nacos.core.auth.admin.enabled` 的缺省行为（文档只明确 3.3 缺省值及 Client API 的升级变化；源码为当前 main）。
- 3.3.1 发布 tag 与 main @ 6ba5e325 在认证实现上的差异未逐行比对；登录/鉴权失败的 `message` 精确文案随插件版本可能变化，未对运行实例抓包。
- 官方 nacos-cli 未实现 OIDC 专用认证类型（仅有 `token` 静态 Bearer）；浏览器授权码/设备码在 CLI 侧的用户体验与安全性取舍需在后续设计票决定。
