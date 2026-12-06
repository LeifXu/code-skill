---
name: typescript-engineering-standards
description: 设计、实现、重构或测试 TypeScript 前端、Node.js 服务、共享库与工具时使用。按任务查阅类型收窄、运行时校验、模块解析、异步错误及编译测试规则。
---

# TypeScript 工程规范

**MUST** 在适用范围内遵守。**DEFAULT** 用于新项目或新实现，允许有依据的项目差异。**OPT-IN** 仅在项目明确采用时生效。

**MUST** 从项目配置、锁文件和实际入口确认 TypeScript、运行时、构建器和模块制式。沿用现有 JavaScript 与 TypeScript 的边界，迁移须由项目决定。

| 当前任务 | 查阅 |
| --- | --- |
| 类型定义、泛型、收窄、外部数据解析 | [类型与运行时边界](references/types-and-boundaries.md) |
| 模块接口、ESM/CJS、异步、超时和取消 | [模块与异步](references/modules-and-async.md) |
| tsconfig、包管理、Lint、测试和构建 | [配置与验证](references/tooling-and-testing.md) |

变更后端行为时按影响选读[服务边界与事务](../backend-engineering-standards/references/service-boundaries.md)、[API 与错误](../backend-engineering-standards/references/api-and-errors.md)、[可观测性](../backend-engineering-standards/references/observability.md)或[业务行为测试](../backend-engineering-standards/references/testing.md)。数据库字段契约、结构与查询性能使用[数据库设计规范](../database-design-standards/SKILL.md)。Vue、React 等框架机制按其实际项目规范处理。
