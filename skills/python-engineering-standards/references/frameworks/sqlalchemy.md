# SQLAlchemy Session 与事务

- **MUST** 先确认 SQLAlchemy 主版本、同步或异步 Engine、驱动及项目 Session 工厂。本参考使用 2.x 文档中的 API。应用生命周期管理 Engine 与连接池，请求或工作单元管理 Session。同步 Session 按线程使用，异步 `AsyncSession` 按并发任务使用。并发子任务需要独立 Session，其写入也不再自动共享父事务。
- **DEFAULT** 用 Session 上下文和 `session.begin()`、`async with session.begin()` 或项目等价机制表达提交、回滚和关闭。多个持久化步骤使用同一 Session。根据驱动和 Session 配置理解 autobegin、autoflush 及提交后过期时机，避免在调用链末端才意外触发写入或 I/O。
- **MUST** `flush()` 用于向当前事务发送变更及取得生成值，提交由事务负责人控制。flush 失败后，再用同一 Session 前需要显式回滚或退出其事务上下文。用实际驱动验证提交、故障回滚和映射语义。
- **MUST** 异步模式避免普通属性访问隐式加载。按需 eager load、显式刷新或使用版本支持的 `AsyncAttrs`。检查序列化前属性是否已加载，特别是提交后和关闭 Session 后。设置 `expire_on_commit=False` 应与一致性及刷新策略相符。

官方资料见 [Session Basics](https://docs.sqlalchemy.org/en/20/orm/session_basics.html)、[Asyncio](https://docs.sqlalchemy.org/en/20/orm/extensions/asyncio.html)。
