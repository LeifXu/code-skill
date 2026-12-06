# SQLx 持久化实现

- **MUST** 确认 SQLx 版本、runtime、驱动 feature 和目标数据库。应用复用连接池并管理关闭，按容量与操作期限配置获取连接。事务内查询通过同一事务的底层连接执行（相应版本下，持有 `Transaction` 值时使用 `&mut *tx`），避免误用 pool 在其他连接执行。操作成功后显式提交，失败需在可观察处回滚，未结束事务的 Drop 回滚行为按实际驱动和版本理解。
- **MUST** 参数通过驱动占位符与绑定传入。需要动态 SQL 结构时，标识符或片段来自预定义的可信映射。检查结果是否允许缺失、列可空性及数据库类型到 Rust 类型的映射，按真实查询语义选择 `fetch_optional`、`fetch_one` 等 API。真实数据库语义用目标驱动和隔离数据库验证；表结构、索引与查询性能按[数据库设计规范](../../../database-design-standards/SKILL.md)和[查询性能与索引优化](../../../database-design-standards/references/query-performance.md)选读。
- **OPT-IN** 项目采用 `query!` 等编译期校验时，按所用版本维护目标 schema 或 offline 元数据（如项目的 `.sqlx`），CI 核对元数据更新。查询编译通过仅证明当前用于检查的元数据和映射具有相应形状。

官方资料见 [Pool](https://docs.rs/sqlx/latest/sqlx/struct.Pool.html)、[Transaction](https://docs.rs/sqlx/latest/sqlx/struct.Transaction.html)、[query!](https://docs.rs/sqlx/latest/sqlx/macro.query.html)。
