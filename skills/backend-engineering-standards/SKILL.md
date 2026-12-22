---
name: backend-engineering-standards
description: 设计或修改后端服务的用例边界、权限、事务、外部依赖调用、后台任务与消息、API 契约、错误处理、可观测性或行为测试时使用。跨语言共享行为要求，具体实现沿用适用的语言、框架及项目规范。
---

# 通用后端工程规范

**MUST** 表示在适用范围内必须遵守。**DEFAULT** 是新项目或新契约的默认选择，允许有明确依据的项目差异；未标注的条款按 **DEFAULT** 处理。**OPT-IN** 仅在项目明确采用后生效，采用后须一致实施。已发布契约和项目已记录的选择优先于 **DEFAULT**。

| 任务 | 适用条款 |
| --- | --- |
| 架构、业务用例、权限、依赖、外部调用、事务、后台任务或消息消费 | [服务边界与原子性](references/service-boundaries.md) |
| HTTP 接口、字段、幂等、回调、失败语义或公共契约说明 | [API 与错误](references/api-and-errors.md) |
| 日志、追踪、指标或异常恢复 | [可观测性](references/observability.md) |
| 新增或改变业务行为、选择测试证据 | [同变更补测与测试边界](references/testing.md) |

语言及框架规范决定类型、工具和适配方式，已从中取得的条款可直接复用。表结构、字段约束、查询性能、迁移和数据库并发算法归[数据库设计规范](../database-design-standards/SKILL.md)。
