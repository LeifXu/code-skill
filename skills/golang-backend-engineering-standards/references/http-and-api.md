# Gin 入口与 API 契约

新增或变更 HTTP API 遵循[共享 API 契约与错误](../../backend-engineering-standards/references/api-and-errors.md)，依据项目权威契约及真实响应识别已有客户端行为。

## 路由、DTO 绑定与中间件

- `initialize/router.go` 装配路由和中间件。同时存在管理接口和平台回调时，优先分设 `internal/router/admin`、`internal/router/webhook`（如 `/api/v1/accounts` 与 `/webhook/photonpay`）。
- 在 `internal/dto` 按接口用途定义请求、查询及结果结构（如 `CreateOrderRequest`、`ListOrdersQueryRequest`、`OrderResponse`），分页条目也使用入口 DTO。`binding`、`json`、`form` 等协议标签只放在 DTO。
- Handler 从 path、query、header、body 绑定并校验外部输入，失败走统一参数错误映射，不进入 Service。简单查询传业务键，复杂用例构造 Command 或 Query。
- Controller 将 `c.Request.Context()` 传入 Service；Service 或 Storage 内部记录变化不能自动暴露到响应。返回时由 Controller 或 assembler 选择输出字段，成功和失败都只通过公共响应包封装一次。Controller 不直接执行事务、拼 SQL 或定义零散错误码。
- 默认中间件职责包括生成或传播 `request_id`、记录访问摘要、Recovery 捕获 panic，以及 auth 认证与入口权限校验，使关联标识在 Gin 上下文、请求 `context.Context` 和响应头中可取。资源和状态相关的业务权限由用例判断。

## 骨架默认协议

- **DEFAULT** 新 Go 项目采用版本化资源路由（如 `GET /api/v1/accounts/single`）。成功返回 HTTP 200 或 201、业务码 0；参数错误、未认证、无权限、未命中、冲突及内部故障分别映射到 400、401、403、404、409、500。
- `common/e` 统一登记业务码、公开消息和 HTTP 映射，`common/retcode` 输出 `code`、`message` 及可选 `data`，中间件通过 `X-Request-Id` 返回请求标识。
- 已有 API 保持发布契约。选用动作路由、统一 HTTP 200 或浏览器 Cookie 登录态的项目，按记录范围查阅 [Web SaaS 可选协议](web-saas-api.md)。第三方回调按平台契约注册、验签和应答。

## 类型、字段与契约源

- **权威契约**：Design-first 项目按维护中的 OpenAPI（如 `openapi/openapi.yaml`）实现 Gin 路由、绑定和 DTO；Code-first 项目从指定的 Go 声明、类型或注解生成契约并检查差异。新服务接口设计须明确权威来源、实现顺序和[实际 Gin 路由验证方式](testing.md#http-契约测试)。功能意图、状态含义及对接说明写在对应功能文档或 `openapi/API对接说明.md`。
- **时间与金额**：Go 时间点用 `time.Time`，按现有协议输出带时区的 RFC 3339 字符串，在契约中注明精度和可空性。金额采用最小单位整数或已有 Money/十进制类型；展示主币单位时按币种精度换算并返回 `currencyCode`，已有项目沿用其字段及数字或字符串表示。
- **对外枚举与验证**：对外枚举使用稳定字符串值，Go 用具名类型和常量，展示文案归客户端。重构前记录代表性成功及失败样例，用真实 Gin 路由对照状态、业务码及类型、响应字段和追踪头；分页同时断言空页、条目 DTO 和元数据。
