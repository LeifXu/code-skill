# 错误处理、错误码与可观测性

失败分类、兼容迁移和诊断遵循[共享 API 与错误](../../backend-engineering-standards/references/api-and-errors.md)及[共享可观测性](../../backend-engineering-standards/references/observability.md)。

## Go 错误链与入口映射

- Service、Storage 和外部 Client 签名返回标准 `error`，不用 `panic` 替代错误返回，不无故忽略错误返回值。需要补充操作语义时用 `fmt.Errorf("…: %w", err)`，需要携带分类时使用已有错误类型或实现 `Unwrap`，不逐层机械重复包装。
- Storage 或 Client 用 `errors.Is` 识别未命中、`context.Canceled`、`context.DeadlineExceeded` 等已知错误，用 `errors.As` 提取驱动或 SDK 类型化原因并保留错误链。用例区分未命中、业务冲突与依赖故障（如存储不可用映射为已登记系统错误并保留底层原因）。
- Gin 入口用 `errors.Is` / `errors.As` 统一映射绑定、鉴权、用例错误及 Recovery。`common/e` 维护错误类型、码、公开消息与协议映射，`common/retcode` 负责封装；未知错误或 panic 使用通用系统码，确保底层原因不直接暴露到响应。

## 字符串码与历史兼容

骨架默认使用[整数码表](../assets/templates/gin-layered-skeleton/common/e/code.go)，新增细分码须登记 HTTP 状态和消息。采用字符串错误码的项目在公共包使用具名类型和显式常量（新业务失败用 `BIZ_`，新系统失败用 `SYS_`，单点登记）：

```go
type Code string

const (
    // OrderNotCancellable 表示当前订单状态已不允许取消。
    OrderNotCancellable Code = "BIZ_ORDER_NOT_CANCELLABLE"
    // OrderStoreUnavailable 表示订单存储暂时无法完成请求。
    OrderStoreUnavailable Code = "SYS_ORDER_STORE_UNAVAILABLE"
)
```

HTTP 状态策略独立于码值类型。只改 Go 常量名时保留已发布码值；整数改字符串会改变 JSON 类型，非前缀历史码分批兼容迁移或随新 API 版本切换。用契约测试覆盖包装后的系统错误与未登记码。

## 日志与请求标识

启动时配置 logger 并注入复用（骨架 [zap 适配](../assets/templates/gin-layered-skeleton/logger/log.go)示范对驱动与未知错误生成安全摘要），正常流程不逐步打日志。每次请求必须有 `request_id`（优先传播上游值，缺失则生成），写入 Gin 上下文、`context.Context` 及响应头，响应体省略 `traceId`。访问日志使用 Gin 路由模板而非原始路径参数或查询串；错误日志须含入口错误码和 `request_id`。

| 场景 | 入口行为 |
| --- | --- |
| 默认协议资源未命中 | 访问日志记录 HTTP 404 |
| 统一 HTTP 200 项目的预期业务失败 | 记录 WARN、业务码和 `request_id`，返回可展示消息 |
| 存储故障或未知错误 | 包装传递错误链；入口记录一次 ERROR（含资源标识与安全诊断类别），返回公开系统消息 |
| panic | Recovery 记录一次 ERROR（含 `request_id`、panic 类型及堆栈），终止处理，仅在响应未写出时应答 |

Gin 路由测试捕获日志核对响应头、标识与级别；登录态相关改动用虚构凭证验证脱敏。
