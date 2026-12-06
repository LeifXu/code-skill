---
name: golang-backend-engineering-standards
description: 设计、实现、重构、测试或评审 Go 后端服务时，查阅 Go 类型、包与接口、依赖装配、Gin 协议适配和 Go 持久化实现。按任务衔接跨语言后端契约和数据库设计规范。
---

# Go/Gin 后端工程规范

## 按任务读取

用户要求及项目既有目录、组件、对外契约优先。设计或实现前必读适用条款，已读复用。§指所链接文档的标题或节号。

| 任务 | 必读 |
| --- | --- |
| 新建服务、基础包结构或依赖边界变更 | [01](references/01-系统架构与包结构.md)、[共享服务](../backend-engineering-standards/references/service-boundaries.md)、[09](references/09-单元测试与集成测试规范.md)§架构边界测试，新建另查装配 |
| 启动装配或外部 Client | [04](references/04-基础设施组件.md)、共享服务§依赖与资源。装配取 04§启动依赖和 01§默认装配，Client 选相关条款 |
| Service、用例、跨层调用 | [03](references/03-应用服务与领域服务.md)、01§Go 包与依赖方向、共享服务 |
| Controller、绑定、API 契约 | [02](references/02-入口层规范.md)。增改路由、公开字段、错误或 API 行为加 [06](references/06-API设计规范.md)、[共享 API](../backend-engineering-standards/references/api-and-errors.md)、09§HTTP 契约测试。项目采用才查 [06a](references/06a-Web-SaaS项目API约定.md) |
| 查询、ORM 映射 | [05](references/05-Go持久化规范.md)§映射与查询。关键写入加 05§关键写入结果 |
| 数据库事务 | 03§事务绑定、05§关键写入结果、共享服务§原子性。使用 GORM 加 05§GORM 事务执行 |
| 表、键及生成（含公开业务 ID）、字段契约、约束、索引、查询性能、并发算法、迁移、回填、初始化 | [数据库专项](../database-design-standards/SKILL.md)按决策选读，查询调优见[查询性能](../database-design-standards/references/query-performance.md) |
| 日志、追踪、故障处理、错误码 | 观测查 [07](references/07-日志与可观测性规范.md)与[共享观测](../backend-engineering-standards/references/observability.md)。错误处理查 [08§Go 错误链](references/08-错误处理与代码注释规范.md#go-错误链与入口映射)、共享 API§错误与响应。改码加 08§字符串码与历史兼容 |
| 业务行为变更、补测或评审测试 | 09、[共享行为测试](../backend-engineering-standards/references/testing.md) |
| 格式、命名、代码组织 | [10](references/10-Go代码风格与格式化规范.md)§1、§2、§7，按需选 |
| 增改导出声明、跨层接口、DTO 字段、业务枚举 | 10§6，按声明选 [10a](references/10a-分层代码注释规范.md)§各层公开入口或§对外 DTO 与枚举。纯文字设计仅在确定重要调用契约、公开字段或枚举语义时选读 |

设计或变更跨层接口、I/O 方法契约、请求上下文传播、数据库事务、外部调用、超时、取消或错误传播，必读 10§3 与 08§Go 错误链。纯格式化、I/O 契约不变的局部查询只取对应条款。普通解释和日志阅读按疑点选读。

## 交付前自检

架构或后端设计、复杂业务实现、跨层重构按范围核对选型、项目版本、默认偏离依据、必读条款、职责与依赖装配、Context 签名与取消、错误链、关键写入、事务边界与提交回滚、API 权威来源与兼容验证、默认执行的架构测试。纯设计交代实施约束与验证方案，遵守任务授权。
