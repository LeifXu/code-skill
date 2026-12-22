# 应用服务、持久化与事务

按[服务边界与原子性](../../backend-engineering-standards/references/service-boundaries.md)组织用例与持久化。表结构、键、字段、索引、迁移和方言规则归[数据库设计规范](../../database-design-standards/SKILL.md)，慢查询与索引分析见[查询性能](../../database-design-standards/references/query-performance.md)；无性能疑问的普通查询不加载全套数据库规则。

## 用例编排与消费方接口

- 简单项目可将编排与规则放在 `internal/service`；复杂状态判断或多用例共享规则按需拆出。层间禁止依赖见[包与依赖方向](architecture-and-wiring.md#go-包与依赖方向)。
- 简单查询直接收业务键，返回无 HTTP 标签的业务结果；复杂用例使用显式业务入参（如 `CreatePayoutCommand`），供 HTTP、Job 或消息入口复用；不为简单查询引入纯同名拷贝的入参层。
- 在 Service 所在包按用例定义最小接口（如 `AccountReader`），不机械复制实现的所有方法，也不为 mock 定义过宽接口。

## 持久化分工与查询映射

| 内容 | 推荐位置 | 职责 |
| --- | --- | --- |
| 持久化 Model | `internal/model/<entity>_model.go` | 映射列名、可空性与类型，ORM 标签留在此处 |
| 业务数据与状态 | `internal/do/` 或领域包 | 表达业务语义，供 Service 和 Storage 交换数据 |
| 存储实现 | `internal/storage/` | 执行查询、转换对象、识别约束错误；sqlc 按项目配置生成，sqlx/GORM 查询细节留在 Storage |
| 连接装配 | `config/`、`initialize/` | 单库单连接池；多数据源分别创建连接池并注入对应 Storage |

- **时间与状态**：非空时间用 `time.Time`，可空时间用 `*time.Time` 或项目已有可空类型；时间点保持连接与读写 UTC 约定，业务日期按字段语义映射。应用负责审计时间时关闭会覆盖它的 ORM 自动行为。状态用具名字符串类型和常量，Storage 转换并校验持久化值。
- **查询与约束**：方法按语义命名（如 `GetByID`、`ListByStatus`），区分未命中与查询失败；核对复杂 SQL 与 ORM 预加载行为，将重复键等数据库约束错误映射为用例可识别错误。字段长度、可空性、数值范围或精度变化时核对[跨层字段契约](../../database-design-standards/references/field-contracts.md)。

## 关键写入结果

- 先检查 GORM 的 `Error` 或返回错误。当写入成功取决于影响范围时（状态迁移、条件更新、库存扣减或[乐观版本锁](../../database-design-standards/references/schema-conventions.md#字段与写入语义)），必须核对 `RowsAffected` 是否符合预期；使用 `database/sql` 时同时检查 `Result.RowsAffected()` 的返回错误。
- 结合数据库、SQL 和驱动选项解释行数（如 MySQL 启用 `clientFoundRows` 返回匹配行数，默认返回变更行数）。零行仅在符合该操作契约时才算成功，偏离预期须分类并按事务约定处理。

## 事务绑定与执行

- **跨层绑定**：单次查询只依赖读接口。跨写入时，Service 定义回调所需的最小 writer 并决定操作顺序，Storage 将绑定事务的 writer 传给回调（对照[订单用例](../assets/templates/gin-layered-skeleton/internal/service/order_service.go)与 [GORM writer](../assets/templates/gin-layered-skeleton/internal/storage/order_storage.go)）。锁、隔离级别与重试条件不由 ORM 默认行为推断。
- **GORM / SQL 事务边界**（依据 [GORM Transaction](https://gorm.io/docs/transactions.html) 与 [Go 事务 API](https://go.dev/doc/database/execute-transactions)，按项目版本核实）：
  - 用调用方 `ctx` 启动最外层 `Transaction`，回调内只用传入的 `tx`。必须撤销写入的业务拒绝和数据库错误返回非空 `error` 触发回滚；返回 `nil` 才尝试提交。
  - **需持久化的业务拒绝**（如幂等失败或拒绝原因记录）：在事务内写入记录后回调返回 `nil`，业务结果暂存用例局部；待确认最外层 `Transaction` 提交成功后，再转为对外业务失败返回。补测须覆盖拒绝提交、回滚分支及提交出错。
  - 处理最外层 `Transaction` 最终错误。`database/sql` 的 `BeginTx` Context 取消会触发回滚；连接中断等使提交结果无法确认时（GORM 事后回滚亦无法确认库状态），按[结果未知](../../backend-engineering-standards/references/service-boundaries.md#原子性)处理。
