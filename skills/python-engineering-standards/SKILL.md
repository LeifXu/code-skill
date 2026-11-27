---
name: python-engineering-standards
description: 设计、实现、重构或测试 Python 脚本、数据处理、工具、库和服务时使用。按任务查阅模块、类型、异常、异步及工具链规则，实际使用 FastAPI、Django 或 SQLAlchemy 时选读对应实现。
---

# Python 工程规范

**MUST** 在适用范围内遵守。**DEFAULT** 用于新项目或新实现，允许有依据的项目差异。**OPT-IN** 仅在项目明确采用时生效。

**MUST** 先从项目配置、锁文件、CI 或部署入口确认支持的 Python 和相关依赖版本，保留现有工具链和公开契约。一次性脚本可直接组织为函数和入口，重复使用的逻辑再提取模块。按当前变更选读。

| 当前任务 | 查阅 |
| --- | --- |
| 脚本、包、导入、数据模型、类型和异常 | [模块、类型与异常](references/code-and-types.md) |
| 并发、取消、文件与连接释放 | [异步与资源](references/concurrency-and-resources.md) |
| 打包、环境、锁定、静态检查或测试 | [工具链与测试](references/tooling-and-testing.md) |
| FastAPI 路由、校验、依赖与响应 | [FastAPI](references/frameworks/fastapi.md) |
| Django 应用、ORM、生命周期和事务 | [Django](references/frameworks/django.md) |
| SQLAlchemy Session、异步 ORM 和事务 | [SQLAlchemy](references/frameworks/sqlalchemy.md) |

后端工作由 [API 与错误](../backend-engineering-standards/references/api-and-errors.md)、[服务边界与事务](../backend-engineering-standards/references/service-boundaries.md)、[可观测性](../backend-engineering-standards/references/observability.md)及[业务行为测试](../backend-engineering-standards/references/testing.md)维护相应契约，按影响选读。字段契约、关系模型、迁移及数据库并发策略使用[数据库设计规范](../database-design-standards/SKILL.md)。
