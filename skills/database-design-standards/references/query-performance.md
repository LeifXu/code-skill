# 查询性能与索引优化

用于索引设计与评审、判断查询是否走索引、执行计划分析、慢查询定位及 SQL 改写。只处理本次涉及的查询和表。
结论以目标引擎、实际版本、代表性数据量和真实参数的执行计划为准；没有执行计划时，结论标为推断。

## 先确定事实

- 取得实际执行的 SQL 和参数：ORM 生成语句、预加载与分页附带的 `COUNT` 以及循环中的 N+1 查询，不按方法名推断。
- 确认表结构、现有索引、数据量、值分布、调用频率、延迟目标和读写比例。低频小表的全表扫描不一定是问题。
- 慢查询来源：MySQL/MariaDB 慢查询日志与 `performance_schema`，PostgreSQL `pg_stat_statements`、`auto_explain`。

## 索引设计

- 从高频或关键查询的过滤、连接、排序、分组和返回列出发设计索引，不为每个列单独建索引。
- 联合索引列序：等值条件列在前，范围条件列随后；排序列能衔接在等值列之后时可消除排序。范围条件之后的列通常不能继续用于定位。例如按商户等值过滤并按时间取最近记录，评估 `(merchant_id, gmt_create)`。
- 选择性低的列（状态、布尔）单独建索引通常收益有限；与高选择性列组合，或在 PostgreSQL 用部分索引覆盖少量热点值。
- 覆盖索引可避免回表，只用于确实高频且返回列稳定的查询，避免把宽列塞进索引。PostgreSQL 可用 `INCLUDE`，仅索引扫描还依赖可见性映射。
- InnoDB 二级索引隐含主键列；主键宽度影响所有二级索引大小。
- 新增前检查冗余：`(a)` 被 `(a, b)` 覆盖通常冗余，唯一约束本身已提供索引。删除索引前确认没有查询、唯一性或外键依赖它，并参考使用统计（MySQL `sys.schema_unused_indexes`、PostgreSQL `pg_stat_user_indexes`），统计周期需覆盖低频任务。
- 每个索引都增加写入、存储、缓冲占用和迁移成本；写入密集表需权衡。

## 常见不走索引的原因

- 违反最左前缀：联合索引 `(a, b, c)` 只查 `b`、`c`。MySQL skip scan（8.0.13+）仅在特定条件下生效，不作为设计依据。
- 对索引列使用函数、表达式或运算：`DATE(gmt_create) = ?`、`amount + 1 = ?`。改写为对原列的范围条件，或建立目标引擎支持的函数/表达式索引。
- 隐式类型转换：字符串列与数字比较、两侧字符集或排序规则不一致的连接列。参数类型与列类型保持一致。
- 前导通配符 `LIKE '%x'`；需要包含匹配时评估全文索引或 PostgreSQL `pg_trgm`。
- `OR` 连接不同列、`NOT IN`、`!=`、`IS NOT NULL` 等低选择性条件，优化器可能合理地选择全表扫描。必要时改写为 `UNION ALL` 或调整索引。
- 优化器估算扫描比例过高、统计信息过期或数据倾斜导致误判。先更新统计信息并核对估算行数与实际行数的差距，不首先使用索引提示。

## 读执行计划

MySQL/MariaDB `EXPLAIN`（MySQL 8.4 及 8.0.18+ 可用 `EXPLAIN ANALYZE`，MariaDB 用 `ANALYZE`）：

- `type`：`const`/`eq_ref`/`ref`/`range` 为索引访问，`index` 为全索引扫描，`ALL` 为全表扫描。
- `key` 为实际使用的索引，`key_len` 判断联合索引用到几列，`rows`、`filtered` 为估算值。
- `Extra`：`Using index` 为覆盖索引；`Using index condition` 为索引下推；`Using filesort`、`Using temporary` 需结合数据量判断是否可由索引消除。

PostgreSQL `EXPLAIN (ANALYZE, BUFFERS)`：

- 区分 `Seq Scan`、`Index Scan`、`Index Only Scan`、`Bitmap Heap Scan`；小表或高比例命中时顺序扫描可能更优。
- 对比估算 `rows` 与实际 `rows`，差距大时检查统计信息（`ANALYZE`、扩展统计）。关注 `Rows Removed by Filter`、`Heap Fetches`、外部排序和 `loops`。

安全边界：`EXPLAIN ANALYZE` 和 MariaDB `ANALYZE` 会真实执行语句，作用于写语句时会修改数据，必须在授权环境中执行，PostgreSQL 写语句放入事务并回滚。生产环境优先使用不执行的 `EXPLAIN` 并评估负载。

## SQL 改写

- 深分页 `LIMIT n OFFSET m` 的成本随偏移增长；按契约改为基于有序唯一键的游标（keyset）分页，或先用覆盖索引取主键再回表。
- 只取需要的列，不用 `SELECT *` 妨碍覆盖索引并增加传输。
- 精确 `COUNT(*)` 在大表上成本高；按产品契约考虑估算值、缓存计数或取消总数。
- 用批量查询或 `JOIN` 消除 N+1，批量 `IN` 列表控制大小。
- 连接列两端类型和排序规则一致且有索引；关联子查询无法优化时改写为 `JOIN` 或 `EXISTS` 并对比计划。
- 大批量更新和删除按主键或索引范围分批，控制事务时长、锁范围和复制延迟。

## 锁与写入性能

- InnoDB 的锁加在索引记录上：`UPDATE`/`DELETE`/`SELECT ... FOR UPDATE` 的条件未命中合适索引时会扫描并锁住大量行；在可重复读下还有间隙锁。为这类条件建立索引是并发正确性与性能共同的要求。
- 热点行更新、长事务和大事务导致锁等待与死锁；先定位等待链（MySQL `performance_schema.data_lock_waits`、PostgreSQL `pg_locks`、`pg_stat_activity`），再调整访问顺序、拆分事务或改用原子更新。
- 在大表上创建或删除索引按[迁移与回填](migrations.md)评估在线 DDL、锁和复制影响；PostgreSQL 用 `CREATE INDEX CONCURRENTLY`（不能在事务块中执行，失败会留下无效索引）。

## 验证与交付

- 优化前后用同一 SQL、参数和数据规模对比执行计划、扫描行数、耗时及缓冲读取；多次运行区分冷热缓存。
- 说明新增索引的写入与存储代价，以及受影响的其他查询。
- 不擅自修改数据库全局参数、强制索引提示或优化器开关；确有必要时说明原因、范围和回退方式。

## 官方依据

- [MySQL EXPLAIN 输出](https://dev.mysql.com/doc/refman/8.4/en/explain-output.html)
- [MySQL 联合索引](https://dev.mysql.com/doc/refman/8.4/en/multiple-column-indexes.html)
- [MySQL InnoDB 锁](https://dev.mysql.com/doc/refman/8.4/en/innodb-locking.html)
- [PostgreSQL 使用 EXPLAIN](https://www.postgresql.org/docs/17/using-explain.html)
- [PostgreSQL 索引类型与仅索引扫描](https://www.postgresql.org/docs/17/indexes.html)
