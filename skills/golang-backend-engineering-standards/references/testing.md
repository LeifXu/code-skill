# Go/Gin 测试规范

行为变更须按[共享行为测试](../../backend-engineering-standards/references/testing.md)同变更补测。

## 文件与运行方式

| 测试 | 位置与命令 | 运行条件 |
| --- | --- | --- |
| 单元、HTTP 契约 | 被测包旁的 `*_test.go`，`go test ./...` | 使用 `testing`、表驱动子测试、`net/http/httptest` 和小型替身；无需外部服务或凭证 |
| 架构边界 | 模块内的 `*_test.go`，随 `go test ./...` 执行 | 用标准库解析 Go import 或检查包依赖图 |
| 基础设施集成 | 如 `orders_integration_test.go`，文件首行 `//go:build integration` 后空一行；`go test -tags=integration ./...` | 显式启用后运行包含集成用例的测试集。只改文件名不会隔离测试 |

使用同包测试或外部 `package xxx_test` 均可。通过构造器传入消费方定义的最小接口，优先手写小型 stub 或 fake；沿用项目已有 mock 工具。生产类型只公开业务需要的方法。

## 架构边界测试

**Go 强制要求**：新建服务时建立随 `go test ./...` 默认执行的架构测试。架构边界、基础包结构或允许与禁止的依赖约定发生变化时，必须同步更新该测试。纯文字架构设计应根据[包与依赖方向](architecture-and-wiring.md#go-包与依赖方向)及项目约定写明测试需验证的边界。

例如 Controller 禁止依赖 Storage、Model 或 ORM，Service 禁止依赖 Gin、ORM 或具体 Storage，Storage 禁止依赖接口 DTO；Storage 可实现 Service 定义的接口，initialize 可导入双方。[骨架测试](../assets/templates/gin-layered-skeleton/internal/architecture_test.go)演示检查生产包的 Controller 和 Service 直接导入。项目另设领域包、缓存客户端或外部 SDK 时，按项目的依赖约束补充检查。

## HTTP 契约测试

Controller 或路由测试用实际注册函数挂载 Gin Handler，注入 Service 替身，用 `httptest.NewRequest` 和 `NewRecorder` 对照项目权威契约覆盖成功及相关失败，核对 URL、方法、绑定、适用鉴权、重要 JSON 字段及类型、HTTP 状态、业务码和追踪头。绑定非法时断言 Service 未调用。涉及已发布契约时，覆盖受影响的兼容行为。装配在 initialize 时，测试可以放在装配点，无需启动应用或数据库。

## 对应层的 Go 断言

- Service 的事务替身在 `WithinTx` 中执行回调并传入测试 writer。断言调用参数、影响结果的顺序及错误传播，例如创建订单失败后不会追加状态，追加失败则返回错误。见[订单编排测试](../assets/templates/gin-layered-skeleton/internal/service/order_service_test.go)。
- 领域规则直接调用实体或规则方法，表驱动覆盖允许与拒绝的状态转换、边界和幂等，断言可识别错误与状态是否改变。需读取外部信息时注入最小替身。

## 集成测试环境

默认测试不连接数据库、Redis、MQ 等外部服务。Model 转换可用表驱动单测。驱动编解码、复杂 SQL、分页排序、唯一性、多数据源路由、锁和事务提交或回滚用隔离实例验证。涉及 MySQL、MariaDB 或 PostgreSQL 方言时必须用对应引擎，优先临时容器或专用测试库。骨架 SQLite 仅演示基本事务行为。

Redis 锁、TTL 和原子操作在独立 Redis 实例中隔离数据。外部 HTTP 协议用本地 `httptest.Server` 验证请求、响应和错误映射；纯序列化可直接单测。用 `t.TempDir()`、`t.Cleanup` 或事务回滚释放测试资源。
