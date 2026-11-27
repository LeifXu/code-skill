# FastAPI 实现

## HTTP 绑定与依赖解析

- **MUST** 核对实际 FastAPI、Starlette 和 Pydantic 版本。用 path、query、body 等绑定方式及 Pydantic 模型表达外部请求，用 `response_model` 或适用的返回类型声明及过滤公开响应。直接返回 `Response`、流或文件时负责相应的响应契约。按所用 Pydantic 版本和契约选择校验、类型转换和序列化，验证字段省略和 `null` 等边界行为。
- **MUST** Python 类型注解声明预期类型，Pydantic 执行运行时校验且默认可能转换输入，公开 API 契约决定接受哪些输入和转换。契约要求特定 JSON 类型且禁止隐式转换时，为相关字段选择实际版本支持的严格校验或显式验证器，并通过实际路由覆盖合法类型及本应拒绝的可转换类型。以实际输入和解析路径核对行为，路径、查询及请求头按各自的文本输入契约校验。
- **MUST** 路由经 `Depends` 声明所需依赖，由提供函数解析认证信息、组装 Service 和 Repository 或提供项目资源。路由完成参数绑定、调用业务服务及应答映射。连接池和复杂依赖链在装配入口提供，路由不得自行建池或绕过用例直接操作底层数据库。用项目异常处理器映射业务和校验异常。
- **DEFAULT** 版本支持时优先用 `Annotated[Service, Depends(get_service)]` 声明路由依赖。保留旧项目与版本匹配的写法。
- **MUST** `Depends`、`Request`、`HTTPException` 留在 HTTP 适配边界。Service 和持久化组件用[普通 Python 依赖注入](../code-and-types.md#显式依赖注入)，不依赖 FastAPI 请求上下文。直接调用普通函数不会触发 FastAPI 依赖解析，CLI、任务入口和 Service 单测须显式传入依赖。HTTP 请求模型在边界转换为业务或持久化所需参数，避免将其直接作为数据库模型。

## 资源作用域与事务

- **DEFAULT** 用 FastAPI Lifespan 创建并关闭应用级池和外部 Client。应用状态可保存这些资源，由依赖提供函数读取并显式传入组件。请求级解析复用应用资源，用例级连接及事务由执行用例的代码管理。保持清晰的资源所有者及关闭责任，默认用普通提供函数装配，无需第三方 DI 容器。
- **MUST** 区分 FastAPI 请求级依赖缓存与应用资源复用。共享依赖默认在同一请求中复用其结果，只有确需重新求值时才用 `use_cache=False`。检查实际版本和依赖树的作用域，不能凭缓存保证事务连接一致。同步 `def` 路由和依赖由框架调度至线程池，`async def` 直接调用的同步辅助函数仍在调用线程执行，避免阻塞事件循环。
- **MUST** `yield` 依赖用于资源归还及清理，按版本核对作用域、异常传播和流式消费。捕获异常用于清理后应继续抛出，后台任务自行获取资源。FastAPI 0.121.0 起可指定 `Depends(scope="function")`，在应答发送前清理，仅用于响应阶段无需该资源的依赖。采用请求作用域时，核实本版清理时机及外层资源的依赖关系。
- **MUST** 只对业务用例需要原子性的操作开启事务。写请求在返回成功前等待提交，禁止把必要提交留到响应之后执行的 `yield` 清理。操作同一事务的 Repository 接收同一连接，不能各自向池借连接。按实际驱动落实[通用事务语义](../../../backend-engineering-standards/references/service-boundaries.md#原子性)。MySQL/MariaDB 的细节见 [asyncmy](../database/asyncmy.md)。

## 验证

- **MUST** 契约变更通过实际注册的路由验证绑定、OpenAPI 和响应。接口测试可用 `app.dependency_overrides` 替换原提供函数，测试结束恢复本次覆盖的条目和先前值，确保用例隔离。依赖应用资源的测试按所用测试客户端执行 Lifespan。对写接口验证提交失败不会返回成功，与真实数据库回滚验证分别取证。

官方资料见 [FastAPI 依赖](https://fastapi.tiangolo.com/tutorial/dependencies/)、[依赖缓存](https://fastapi.tiangolo.com/tutorial/dependencies/sub-dependencies/)、[并发规则](https://fastapi.tiangolo.com/async/)、[响应模型](https://fastapi.tiangolo.com/tutorial/response-model/)、[Pydantic 严格模式](https://docs.pydantic.dev/latest/concepts/strict_mode/)和[转换表](https://docs.pydantic.dev/latest/concepts/conversion_table/)、[yield 依赖](https://fastapi.tiangolo.com/tutorial/dependencies/dependencies-with-yield/)、[依赖作用域版本差异](https://fastapi.tiangolo.com/advanced/advanced-dependencies/)、[Lifespan](https://fastapi.tiangolo.com/advanced/events/)、[测试覆盖依赖](https://fastapi.tiangolo.com/advanced/testing-dependencies/)。
