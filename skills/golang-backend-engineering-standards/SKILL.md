---
name: golang-backend-engineering-standards
description: 设计、实现、重构、测试或评审 Go 后端服务时，查阅 Go 类型、包与接口、依赖装配、Gin 协议适配和 Go 持久化实现。按任务衔接跨语言后端契约和数据库设计规范。
---

# Go/Gin 后端工程规范

用户要求及项目已有目录、组件和对外契约优先。新 Go 服务默认使用 Gin、GORM、集中装配和手写构造器注入。[分层骨架](assets/templates/gin-layered-skeleton)提供演示账户和订单事务，[项目指令模板](assets/templates/project/AGENTS.md)只记录项目差异。

| 本次工作 | 直接查阅 |
| --- | --- |
| 设计模块、用例或事务 | [Go 分层与包](references/01-系统架构与包结构.md)、[Service](references/03-应用服务与领域服务.md)中涉及的部分；[共享服务边界](../backend-engineering-standards/references/service-boundaries.md)。装配变化再查[基础设施](references/04-基础设施组件.md) |
| Gin HTTP API | [Gin 入口](references/02-入口层规范.md)、[Go API 契约](references/06-API设计规范.md)及[共享 API 与错误](../backend-engineering-standards/references/api-and-errors.md)。项目选用时查[Web SaaS 协议](references/06a-Web-SaaS项目API约定.md) |
| 查询或 ORM 映射 | [Go 持久化](references/05-Go持久化规范.md)。设计表、字段契约、约束、迁移、回填或初始化数据时使用[数据库设计规范](../database-design-standards/SKILL.md) |
| 错误映射或诊断 | 错误映射查[Go 错误](references/08-错误处理与代码注释规范.md)和[共享错误语义](../backend-engineering-standards/references/api-and-errors.md#错误与响应)。日志、追踪或恢复查[Gin 日志](references/07-日志与可观测性规范.md)和[共享可观测性](../backend-engineering-standards/references/observability.md) |
| 行为变更或测试 | [Go 测试](references/09-单元测试与集成测试规范.md)与[行为测试](../backend-engineering-standards/references/testing.md)。业务变更同次补测；架构边界、基础包结构或禁用依赖变化时必须同步维护默认执行的架构测试 |
| 格式、命名、context 或注释 | [Go 风格](references/10-Go代码风格与格式化规范.md)；涉及跨层声明、DTO 或枚举时查[Go 注释](references/10a-分层代码注释规范.md) |

按影响选择表中章节，可用[细分任务索引](references/00-规范索引.md)定位。共享条款已在上下文时直接复用。
