# Web SaaS 项目 API 约定（可选）

**OPT-IN** 项目已有此对外契约，或用户明确选用时，在项目 AGENTS.md 记录适用范围并一致实施。浏览器登录方案单独选用。已发布字段和错误码的兼容要求见[共享 API 契约](../../backend-engineering-standards/references/api-and-errors.md)。

## URL 和输入

- 路径使用小写 kebab-case、复数资源和动作，形如 `/api/v1/{resources}/{action}`。查询用 GET，例如 `/api/v1/users/list-users`；写入用 POST，例如 `/api/v1/users/edit-profile`。资源标识放入 query 或请求体。第三方 Webhook 遵循平台协议。
- 在入口 DTO 中分别定义 body 和 query 参数。分页请求可嵌入一个 Go 分页结构体，复用 `pageIndex`、`pageSize`、`orderBy`、`orderDirection`。在项目契约中明确页码起点、默认值和大小上限。入口校验允许的排序字段和方向，由 Storage 映射到已知列。

## 响应与错误

- 单条响应的顶层字段为 `success`、`code`、`msg`、`data`；成功时 `data` 直接承载入口结果 DTO。分页结果在顶层 `page` 下返回 `totalCount`、`pageSize`、`pageIndex`、`totalPages` 和 `data`，其中 `page.data` 为入口 DTO 数组。空页使用空数组，保留分页字段。
- 已进入应用的接口错误统一返回 HTTP 200，前端使用 `success` 和稳定的 `code` 判断结果。码值类型遵循已有契约；采用字符串前缀或迁移历史码时查[错误码规范](08-错误处理与代码注释规范.md)。参数校验、鉴权失败、Service 错误和可恢复的 panic 均走同一入口错误转换。Service 通过 Go `error` 返回语义，入口用 `errors.Is` 或 `errors.As` 分类。Gin 中间件若已写出响应，应终止处理，避免重复写入。
- 业务失败返回可展示的 `msg`；系统错误、未知错误和 panic 返回公开的通用消息。错误分级、日志字段和失败率统计见[日志与可观测性规范](07-日志与可观测性规范.md)。
- Gin 中间件生成或传播追踪标识，写入请求上下文和日志，通过响应头 `X-Trace-Id` 返回。JSON 响应体不包含 `traceId`。用契约测试验证失败路径同样带该头。

## 浏览器登录态

- 采用该登录方案时，服务端生成随机、不透明的会话 token，使用 Redis 保存和校验会话。Gin 登录处理函数通过 Cookie 写入 token，设置 HttpOnly、SameSite=Lax、Path=/，HTTPS 下设置 Secure。受保护路由从 Cookie 取凭证；登出时使服务端会话失效并清除同路径 Cookie。
- 登录响应和用户信息响应只包含公开 DTO。浏览器用 `/auth/me` 读取当前用户，放在内存或页面请求缓存中。浏览器自动携带 Cookie，无需前端拼装 Authorization 头。
- “记住账号”只在用户同意时保存用于预填的账号。密码、验证码、会话 token、session ID 和 refresh token 均不得写入 localStorage、sessionStorage 或其他 JavaScript 可读的持久化存储。
- 测试登录响应的 Cookie 属性、响应体不含凭证、携带 Cookie 请求当前用户以及登出后原会话失效。Redis 会话仅属于采用该登录方案的项目。
