# Django 应用与 ORM

- **DEFAULT** 应用围绕相关模型及业务能力组织，按项目方式注册 URL、AppConfig 和命令。模型导入及 `AppConfig.ready()` 适合定义或注册，避免在这里查询数据库。明确 signal 执行时机与重复注册风险，关键写入应有可定位的调用入口。
- **MUST** 对 QuerySet 的惰性求值、迭代和关联访问核实实际查询时机。评估 N+1 时选择匹配关系的 `select_related` 或 `prefetch_related`，并核对生成查询及内存开销。批量操作与 `update()` 的 hook 调用情况以对应 API 为准。
- **MUST** 使用 `transaction.atomic(using=...)` 管理实际业务写入，核对数据库别名和 QuerySet 的求值位置。Django 默认 autocommit，嵌套 `atomic` 通常使用保存点。需要恢复数据库异常时在对应的 `atomic` 块外捕获，避免在失效事务内继续查询。依赖提交的后续动作按语义使用同一数据库别名的 `on_commit`。开启 `ATOMIC_REQUESTS` 时核对中间件及流式响应消费的事务边界。
- **MUST** 按 Django 版本辨认异步 ORM 能力。Django 5.2 的异步模式不支持事务，需要事务时将完整单元放入一个同步函数，由 `sync_to_async` 调用。避免在 async 上下文直接求值同步 QuerySet，或跨边界传递有线程约束的连接。
- **DEFAULT** 验证真实提交、提交回调或跨连接可见性时，选择 `TransactionTestCase` 或可证明对应语义的测试方式。普通 `TestCase` 的外层测试事务会影响观察结果。

官方资料见 [应用加载](https://docs.djangoproject.com/en/5.2/ref/applications/)、[事务](https://docs.djangoproject.com/en/5.2/topics/db/transactions/)、[异步支持](https://docs.djangoproject.com/en/5.2/topics/async/)。
