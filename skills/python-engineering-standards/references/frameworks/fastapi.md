# FastAPI 实现

- **MUST** 核对 FastAPI、Starlette 和 Pydantic 的已安装版本。用 path、query、body 等实际绑定方式和可验证的模型表达请求，用 `response_model` 或适用的返回类型声明公开响应和过滤字段。直接返回 `Response`、流或文件时自行实现相应的输出、状态和内容类型契约。Pydantic 的转换、严格模式及序列化按版本和契约选择，显式验证字段省略、`null` 和转换行为。
- **DEFAULT** 路由处理 FastAPI 绑定与响应转换，依赖通过 `Depends` 提供请求资源、身份或项目适配器，业务行为可通过正常入口单独调用。用项目现有异常处理器映射业务异常和校验异常。契约变更核对实际注册路由、OpenAPI 和响应。
- **MUST** 同步 `def` 路由或依赖由框架调度至线程池，`async def` 路径内直接调用的普通辅助函数仍在调用线程执行。异步路径改用异步客户端或显式卸载阻塞调用。确认共享客户端能跨相应的线程或任务边界使用。
- **MUST** 使用 `yield` 依赖及时释放请求资源，核对所用版本在响应发送前、流式消费期间及异常路径的清理时机。支持 `Depends(scope="function")` 的版本（0.121.0 起）可在响应发送前清理，仅用于响应阶段无需该资源的依赖。后台任务自行取得其资源。应用级资源用当前项目的 lifespan 或既有生命周期机制装配并释放。

官方资料见 [并发规则](https://fastapi.tiangolo.com/async/)、[响应模型](https://fastapi.tiangolo.com/tutorial/response-model/)、[yield 依赖与版本差异](https://fastapi.tiangolo.com/advanced/advanced-dependencies/#dependencies-with-yield-httpexception-except-and-background-tasks)、[Lifespan](https://fastapi.tiangolo.com/advanced/events/)。
