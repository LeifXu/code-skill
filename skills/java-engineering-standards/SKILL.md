---
name: java-engineering-standards
description: 设计、实现、重构或测试 Java 应用、工具和后端服务时使用。按实际 JDK 查阅类型、异常、并发和构建规则，实际使用 Spring、Spring Boot 或 MyBatis 时选读对应实现。
---

# Java 工程规范

**MUST** 在适用范围内遵守。**DEFAULT** 用于新项目或新实现，允许有依据的项目差异。**OPT-IN** 仅在项目明确采用时生效。

**MUST** 首先确认构建 JDK、目标运行 JDK、编译目标和实际依赖版本。使用 Spring Boot 时核对 Boot 与 Framework 的版本基线。Java 8 项目只用其支持的语法、类库和依赖，保留构建工具与已有架构。按当前任务取用对应参考。

| 当前任务 | 查阅 |
| --- | --- |
| 包、类型、集合、空值、异常和资源释放 | [类型、异常与资源](references/types-and-resources.md) |
| 共享状态、线程池、Future、取消 | [并发](references/concurrency.md) |
| JDK 目标、Maven、Gradle、静态检查和测试 | [工具链与测试](references/tooling-and-testing.md) |
| Spring Bean、HTTP、配置、异常或声明式事务 | [版本、Bean 与 HTTP](references/frameworks/spring.md#版本bean-与-http) 或[声明式事务](references/frameworks/spring.md#声明式事务) |
| MyBatis Mapper、动态 SQL、映射和会话 | [MyBatis](references/frameworks/mybatis.md) |

后端工作的 [API 与错误](../backend-engineering-standards/references/api-and-errors.md)、[服务边界与事务](../backend-engineering-standards/references/service-boundaries.md)、[可观测性](../backend-engineering-standards/references/observability.md)与[业务行为测试](../backend-engineering-standards/references/testing.md)按实际影响选读。数据库字段契约、结构及查询性能使用[数据库设计规范](../database-design-standards/SKILL.md)。
