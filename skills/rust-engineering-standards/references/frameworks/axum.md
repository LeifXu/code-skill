# Axum HTTP 实现

- **MUST** 核对实际 Axum 及 Tower 版本、路由参数语法和已注册 Router。以 `Path`、`Query`、`State` 等抽取匹配输入，只将一个会消费请求体的 extractor 置于末位。处理输入非法时，核对 rejection 是否需要映射成项目公开错误及状态码。序列化明确的公开返回类型。
- **DEFAULT** 用 Router 的 `State` 提供配置稳定、可共享的依赖。检查跨任务的类型与并发安全，按需要使用轻量 clone 或 `Arc`。请求独享数据通过实际请求上下文传递。保持 handler 处理提取、调用和应答。
- **MUST** 用 `IntoResponse` 或项目适配层映射 handler 错误。会失败的 Tower middleware 或 service 按 Axum 要求转换错误为可发送响应，区分 endpoint 的错误响应和 middleware 的服务错误。按影响通过实际 Router 验证成功和 rejection 路径。

官方资料见 [Extractors](https://docs.rs/axum/latest/axum/extract/index.html)、[State](https://docs.rs/axum/latest/axum/extract/struct.State.html)、[错误处理](https://docs.rs/axum/latest/axum/error_handling/index.html)。
