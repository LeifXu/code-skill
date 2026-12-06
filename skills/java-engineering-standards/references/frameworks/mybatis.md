# MyBatis Mapper 实现

- **DEFAULT** Mapper 表达 SQL、参数与结果映射。跨多表、连接或有类型转换时明确列名、别名和 `resultMap`。核对列可空性、Java 包装类型、枚举及自定义 `TypeHandler` 的双向映射。返回值应反映查询缺失或受影响行的实际语义。
- **MUST** 值参数使用 `#{...}` 绑定。 `${...}` 为原样字符串代入，只用于确需动态标识符或片段且值由固定服务端映射产生的情况。禁用把外部字符串直接代入 SQL。使用 `if`、`where`、`set`、`foreach` 等按项目生成语句，验证空集、无筛选和可选字段不会意外扩大查询或写入范围。
- **MUST** 明确 `SqlSession`、数据源和事务管理器的关系。MyBatis-Spring 中从同一事务管理的数据源装配受管 Mapper，业务调用依 Spring 的事务边界，Mapper 不自行 commit/rollback/close。独立 MyBatis 使用作用域内的 Session，按实际配置管理提交、回滚和关闭，避免跨线程共享普通 Session。
- **DEFAULT** 用目标数据库和实际 Mapper 入口验证动态 SQL、结果映射及同事务失败路径。关系结构、索引、字段约束和迁移按入口链接的数据库设计规范选读，查询性能与执行计划见[查询性能与索引优化](../../../database-design-standards/references/query-performance.md)。

官方资料见 [SQL 映射与绑定](https://mybatis.org/mybatis-3/sqlmap-xml.html)、[动态 SQL](https://mybatis.org/mybatis-3/dynamic-sql.html)、[MyBatis-Spring 事务](https://mybatis.org/spring/transactions.html)。
