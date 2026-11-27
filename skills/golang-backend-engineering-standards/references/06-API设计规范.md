# Go/Gin API 契约

新增或变更 HTTP API，遵循[共享契约与兼容性](../../backend-engineering-standards/references/api-and-errors.md#契约与兼容性)及[共享错误语义](../../backend-engineering-standards/references/api-and-errors.md#错误与响应)。依据项目权威契约及真实响应识别已有客户端行为。

## 骨架默认协议

**DEFAULT** 新 Go 项目采用版本化资源路由（如 `GET /api/v1/accounts/single`）。成功 HTTP 200 或 201、业务码 0；参数错误、未认证、无权限、未命中、冲突及内部故障分别映射到 400、401、403、404、409、500。`common/e` 统一登记业务码、公开消息和 HTTP 映射，`common/retcode` 输出 `code`、`message` 及可选的 `data`，中间件通过 `X-Request-Id` 返回请求标识。

已有 API 保持发布契约。选用动作路由、统一 HTTP 200 或浏览器登录态时，按项目记录的范围查[Web SaaS 协议](06a-Web-SaaS项目API约定.md)。第三方回调按平台契约注册、验签和应答。

## 类型、字段与契约源

- `internal/dto` 按用途命名请求、查询及结果，如 `CreateOrderRequest`、`ListOrdersQueryRequest`、`OrderResponse`。分页条目也使用入口 DTO。Controller 绑定并校验参数，简单用例传业务键，复杂用例构造 Command 或 Query。Service 单独接收 `context.Context`，Controller 或 assembler 选择输出字段。
- 定位项目实际维护的权威契约。Design-first 项目按维护中的 OpenAPI（如 `openapi/openapi.yaml`）实现 Gin 路由、绑定和 DTO。Code-first 项目从项目指定的 Go 声明、类型或注解生成契约，检查生成差异。新服务的接口设计应明确权威来源、实现顺序和[实际 Gin 路由的验证方式](09-单元测试与集成测试规范.md#http-契约测试)。功能意图、状态含义及对接注意事项写在对应功能文档或 `openapi/API对接说明.md`。
- Go 时间点用 `time.Time`，按现有 Go 协议输出带时区的 RFC 3339 字符串，在契约中注明精度和可空性。金额采用最小单位整数或已有 Money/十进制类型。按本 Go 协议展示主币单位时根据币种精度换算并返回 `currencyCode`；已有项目沿用其币种字段及数字或字符串表示。
- 对外枚举使用稳定字符串值，Go 用具名类型和常量，展示文案归客户端。重构前记录代表性成功及失败样例，用真实 Gin 路由对照状态、业务码及类型、响应字段和追踪头。分页同时断言空页、条目 DTO 和元数据。
