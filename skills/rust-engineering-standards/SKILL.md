---
name: rust-engineering-standards
description: 设计、实现、重构或测试 Rust CLI、系统工具、库和服务时使用。按任务查阅所有权、类型、错误、资源、并发及 Cargo 规则，实际使用 Tokio、Axum 或 SQLx 时选读对应实现。
---

# Rust 工程规范

**MUST** 在适用范围内遵守。**DEFAULT** 用于新项目或新实现，允许有依据的项目差异。**OPT-IN** 仅在项目明确采用时生效。

**MUST** 按项目实际 edition、MSRV、工具链和启用的 feature 选用语言特性与 API（确认方式见工具链参考）；框架参考的 API 均以项目锁定的 crate 版本和 feature 为准。**DEFAULT** 普通 CLI 和同步工具沿用简单同步执行，仅在确有并发 I/O 等需求时引入异步运行时。按受影响的机制阅读参考。

| 当前任务 | 查阅 |
| --- | --- |
| 所有权、类型、错误、Drop 和 unsafe | [类型、错误与安全](references/types-and-safety.md) |
| 线程、共享数据、锁和 Future | [并发与异步](references/concurrency.md) |
| Cargo、feature、构建和测试 | [工具链与测试](references/tooling-and-testing.md) |
| Tokio 任务、取消、退出和阻塞边界 | [Tokio](references/frameworks/tokio.md) |
| Axum 路由、Extractor、状态和应答 | [Axum](references/frameworks/axum.md) |
| SQLx 连接池、事务和查询映射 | [SQLx](references/frameworks/sqlx.md) |

后端任务按影响选读[服务边界与事务](../backend-engineering-standards/references/service-boundaries.md)、[API 与错误](../backend-engineering-standards/references/api-and-errors.md)、[可观测性](../backend-engineering-standards/references/observability.md)或[业务行为测试](../backend-engineering-standards/references/testing.md)。字段契约、表结构、查询性能、迁移及数据库并发策略由[数据库设计规范](../database-design-standards/SKILL.md)维护。
