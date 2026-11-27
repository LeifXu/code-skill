---
name: python-engineering-standards
description: 设计、实现、重构或测试 Python 脚本、数据处理、工具、库和服务时使用。按任务查阅语言、uv 工具链、FastAPI Web/API 后端和 asyncmy MySQL/MariaDB 持久化规范。
---

# Python 工程规范

**MUST** 在适用范围内遵守。**DEFAULT** 用于新项目或新实现，允许有依据的项目差异。**OPT-IN** 仅在项目明确采用时生效。

- **MUST** Python 项目用 `pyproject.toml` 声明版本范围和依赖，用 uv 管理 Python、虚拟环境和依赖。**DEFAULT** 新项目选当时最新且依赖支持的 Python 正式稳定版。
- **MUST** 新建 Python Web/API 后端使用 FastAPI 与 Pydantic，显式注入业务服务、持久化组件、数据库资源和外部 Client。MySQL/MariaDB 使用 asyncmy 和参数化原生 SQL，保持无 ORM。普通脚本、CLI、数据处理与非 HTTP 工作程序按各自的任务选读。
- **MUST** 维护已有项目时遵循实际 Python 兼容范围、现有技术栈和公开契约。工具链、框架、驱动或架构迁移须有明确授权。

| 当前任务 | 查阅 |
| --- | --- |
| 脚本、模块、类型、异常与普通 Python 依赖注入 | [模块、类型与异常](references/code-and-types.md) |
| 并发、取消、文件与连接释放 | [异步与资源](references/concurrency-and-resources.md) |
| Python 版本、uv、锁定、静态检查或测试 | [工具链与测试](references/tooling-and-testing.md) |
| 新建 Web/API 后端，或维护 FastAPI 路由、校验、依赖和响应 | [FastAPI](references/frameworks/fastapi.md) |
| MySQL/MariaDB 的连接池、SQL、连接注入和事务实现 | [asyncmy](references/database/asyncmy.md) |

后端工作由 [API 与错误](../backend-engineering-standards/references/api-and-errors.md)、[服务边界与事务](../backend-engineering-standards/references/service-boundaries.md)、[可观测性](../backend-engineering-standards/references/observability.md)及[业务行为测试](../backend-engineering-standards/references/testing.md)维护相应契约，按影响选读。字段契约、关系模型、迁移及数据库并发策略使用[数据库设计规范](../database-design-standards/SKILL.md)。
