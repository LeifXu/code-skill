# asyncmy MySQL/MariaDB 持久化

适用于 MySQL 与 MariaDB。先核对项目锁定的 asyncmy、Python 和数据库版本。API 以项目版本为准，文末的上游标签用于核对示例。

## 连接池、连接与 Cursor

- **MUST** 使用连接池时，在应用或 worker 启动入口用 `await asyncmy.create_pool(...)` 创建。同一进程与事件循环复用所属的池，持久化组件显式接收池、访问组件或借用的事务连接。禁止在每个请求或 Repository 中重新建池。资源所有者关闭池时先调用同步 `pool.close()`，再 `await pool.wait_closed()` 等待回收。
- **DEFAULT** 用 `async with pool.acquire() as conn` 借还连接，用 `async with conn.cursor() as cursor` 释放 Cursor。借用的事务连接由用例装配处归还，持久化方法只管理自己的 Cursor。同一连接按顺序执行协议操作。流式或未缓冲结果在连接归还前按驱动语义消费或结束。
- **MUST** 按所有进程的实际并发与数据库容量配置池的上限，并区分连接建立、借用等待和语句或用例期限。把连接作用域缩到数据库操作，避免持连接等待无关的外部 I/O。通过项目配置和密钥机制提供凭证，核对字符集、TLS 及会话设置，避免将密码或包含凭证的 DSN 写入日志。

## SQL 与结果

- **MUST** 值参数通过驱动传递。例 `await cursor.execute("SELECT name FROM items WHERE id = %s", (item_id,))`，命名参数使用驱动支持的 `%(name)s`。不手工给占位符加引号或插入用户值。表名、字段名和排序方向等 SQL 结构不能作为值绑定，只能由业务键映射到固定允许的 SQL 片段，未知键按契约拒绝。
- **DEFAULT** 批量读用集合查询或分块读取。`IN` 只按元素数量构造占位符，所有元素单独绑定，明确空集合行为。批量写用适用的 `executemany` 或分批语句。按参数、报文容量和事务要求设批次，`executemany` 本身不提供整批原子性。
- **MUST** 区分 `fetchone()` 返回 `None` 的未命中、执行失败及可识别的数据冲突。按真实错误码和约束语义映射预期冲突，保留意外错误及原因链。核对 `DECIMAL` 与 `Decimal` 的精度、`NULL` 与 `None` 的契约、时间列的转换及会话时区。不能从驱动返回的 `datetime` 推断时区。自定义转换器和特殊值以实际驱动与数据库配置验证。
- **MUST** 对成功依赖指定行数的关键写入，在提交前按用例预期核对 `cursor.rowcount`。依据实际驱动、数据库、语句及连接选项解释计数，例如 `UPDATE` 默认计实际变更行数，启用 `CLIENT_FOUND_ROWS` 时计匹配行数。结合写入条件及可用证据区分记录不存在、业务条件不满足和并发冲突，执行异常按错误路径处理。计数不足以区分时，按用例需要补充取证。结果不符合预期时进入用例失败分支，并回滚必须原子完成的相关写入。

## 事务与异常清理

- **MUST** 用例确定事务边界。确认连接实际 autocommit 设置，开启时仍可用 `await conn.begin()` 显式开始事务。关闭 autocommit 时可能隐式开启事务，任何借用路径都应明确结束条件。需一起成功的操作共用一条连接，事务内的持久化方法不另借连接或自行提交。完成全部操作后执行 `await conn.commit()`。将与原子性无关的外部操作安排在事务外。
- **MUST** 失败、取消或超时时，仍可正常通信且处于事务中的连接应尝试 `await conn.rollback()` 后再归还。若驱动已经关闭连接，或协议状态未知、回滚未能完成，应关闭仍打开的连接，避免将不确定的连接作为可复用连接归池。清理覆盖取消与异常出口，保留原始失败，继续传播取消，并给清理设置适当期限。池的归还逻辑不能代替应用主动完成事务。
- **MUST** 提交前后的连接错误需区分。若 `COMMIT` 可能已送达但应答丢失，按结果未知处理，不返回成功，也不能仅凭重试或后续回滚断言前次未提交。业务原子性、外部副作用与重试依据见[通用服务边界与事务](../../../backend-engineering-standards/references/service-boundaries.md#原子性)。

## 验证

- **MUST** 对本次变更影响的数据库或驱动行为，在授权的隔离目标引擎和驱动版本下验证。按影响选择真实提交、第二步失败回滚、取消或超时后连接可再次借用、提交异常处理、关键写入计数、批次或类型映射。使用替身可验证连接传递和失败传播。表结构、索引、字段约束和数据库并发策略使用[数据库设计规范](../../../database-design-standards/SKILL.md)，查询性能与执行计划见[查询性能与索引优化](../../../database-design-standards/references/query-performance.md)。

官方资料见 [asyncmy 上游](https://github.com/long2ice/asyncmy)、[Pool](https://github.com/long2ice/asyncmy/blob/v0.2.14/asyncmy/pool.pyx)、[Connection](https://github.com/long2ice/asyncmy/blob/v0.2.14/asyncmy/connection.pyx)、[Cursor](https://github.com/long2ice/asyncmy/blob/v0.2.14/asyncmy/cursors.pyx)、[类型转换](https://github.com/long2ice/asyncmy/blob/v0.2.14/asyncmy/converters.pyx)、[MySQL 事务](https://dev.mysql.com/doc/refman/8.4/en/commit.html)、[MariaDB 事务](https://mariadb.com/docs/server/reference/sql-statements/transactions/start-transaction)及受影响行数文档 [MySQL](https://dev.mysql.com/doc/refman/8.4/en/information-functions.html#function_row-count)、[MariaDB](https://mariadb.com/docs/server/reference/sql-functions/secondary-functions/information-functions/row_count)。
