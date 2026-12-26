# 调研 Nacos 3.x 运维 API 四种认证方式的接入事实

Type: research
Status: resolved

## 问题

`nacos-admin` 需要支持四种认证：无认证、Nacos 用户名/密码、阿里云 MSE AK/SK、OIDC/OAuth2。查证每种方式对接 `/v3/admin/*` 的事实：

- 登录/换取凭证的端点、请求与响应字段；凭证放在哪个请求头、格式如何
- 凭证有效期、刷新/续期方式、鉴权失败的 HTTP 状态与业务 code
- 阿里云 MSE 认证的实际做法（官方 nacos-cli 的 `aliyun` 认证类型如何实现、AK/SK 怎么参与签名或换 token、需要哪些额外信息如 region/instance）
- OIDC/OAuth2 在 Nacos 3.x 运维 API 的用法（参考 <https://nacos.io/docs/latest/manual/admin/oidc-auth/>：token 从哪来、怎么传给 Admin API、CLI 能否走设备码/浏览器/直接粘贴 token）
- 无认证模式与鉴权开关（`nacos.core.auth.enabled` 等）的关系

产物：带来源链接与版本号的研究笔记，写到 `docs/research/auth-facts.md`（分支 `research/auth-facts`），区分已确认事实与未知；在票里留指针。

## Answer

- `/v3/admin/*` 由 `AuthAdminFilter` 拦截，开关 `nacos.core.auth.admin.enabled` 在 3.3 默认开启；鉴权/授权失败统一 HTTP 403 + `{"code":10001}`，成功 `code=0`。
- 用户名/密码：`POST /nacos/v3/auth/user/login`（form `username`/`password`）返回扁平 `accessToken`/`tokenTtl`（默认 18000 秒）/`globalAdmin`/`username`；无 refresh 端点，到期前重登；登录失败 403 纯文本。Admin API 用 `accessToken` 或 `Authorization: Bearer` 头。
- 阿里云 MSE：开源 Nacos 无服务端 RAM 实现，服务端验签由 MSE 闭源提供；官方 nacos-cli 的 `aliyun` 是每请求 SPAS HMAC-SHA1 签名（`timeStamp`+`Spas-AccessKey`+`Spas-Signature`，AI 资源用 `tenant + "+DEFAULT_GROUP+" + ts`），不换 token，只需 host/port/scheme + AK/SK + namespace，不需 region/instanceId；另有 `token` 静态 Bearer 与专有 `sts-hiclaw`/`sts-agentteams`。
- OIDC：token 由 IdP 签发，经 `Authorization: Bearer` 或 `accessToken` 传给 Admin API，JWKS 验签并校验 iss/exp/aud；CLI 推荐 Client Credentials（同 Java SDK）或直接粘贴 token；Nacos 与官方 nacos-cli 均无设备码流程，浏览器授权码仅控制台 `/v1/auth/oidc/*`。
- 未知：MSE 对 `/v3/admin/*` 的 SPAS 验签 resource 规则/错误响应、v4 签名是否必需、3.3.1 tag 与 main 的差异未实测。

指针：分支 `research/auth-facts`，文件 `docs/research/auth-facts.md` @ `f881cc2e3332cbd844eac90bfb7eb6d4b26394a2`。
