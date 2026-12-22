---
name: golang-backend-engineering-standards
description: 设计、实现、重构、测试或评审 Go 后端服务时，查阅 Go 类型、包与接口、依赖装配、Gin 协议适配和 Go 持久化实现。按任务衔接跨语言后端契约和数据库设计规范。
---

# Go/Gin 后端工程规范

**MUST** 在适用范围内遵守。**DEFAULT** 用于新项目或新实现，允许有依据的项目差异。**OPT-IN** 仅在项目明确采用时生效。用户要求及项目既有目录、组件、对外契约优先。

**MUST** Go 版本以项目为准：沿用 `go.mod` 的 `go` 与 `toolchain` 声明及 CI、部署实际使用的版本，语法与标准库特性不超出该版本，升级须明确授权。**DEFAULT** 仅当项目尚无版本声明时，选用当前最新且依赖支持的 Go 稳定版。

查询 Go 符号优先用 `gopls` CLI（`definition`、`references`、`implementation`），文件诊断用 `gopls check`；按项目配置用 `golangci-lint run` 检查受影响的包，默认不自动修复。两者不在 `PATH` 中时使用 `~/go/bin/` 下的同名命令。

| 当前任务 | 查阅 |
| --- | --- |
| 新建服务、包结构、依赖边界、启动装配或外部 Client | [架构、包依赖与装配](references/architecture-and-wiring.md)、[共享服务边界](../backend-engineering-standards/references/service-boundaries.md)；新建或改边界同读[架构边界测试](references/testing.md#架构边界测试) |
| Gin 路由、Controller 绑定、DTO 或 HTTP API 契约 | [Gin 入口与 API 契约](references/http-and-api.md)。增改公开接口同读[共享 API 与错误](../backend-engineering-standards/references/api-and-errors.md)和[HTTP 契约测试](references/testing.md#http-契约测试)；项目采用才读 [Web SaaS 可选协议](references/web-saas-api.md) |
| Service 用例、消费方接口、ORM 映射、关键写入或事务 | [应用服务、持久化与事务](references/service-and-persistence.md)，涉及跨层边界或事务同读[共享服务边界与原子性](../backend-engineering-standards/references/service-boundaries.md) |
| 错误链、错误码、日志或请求追踪 | [错误、错误码与可观测性](references/errors-and-observability.md)，按影响选读[共享可观测性](../backend-engineering-standards/references/observability.md)或[共享错误响应](../backend-engineering-standards/references/api-and-errors.md#错误与响应) |
| 命名、Context 传播、代码组织、跨层接口或 DTO/枚举注释 | [风格、Context 与分层注释](references/style-context-and-comments.md) |
| 单元测试、契约测试、事务替身或集成测试 | [Go/Gin 测试规范](references/testing.md)、[共享行为测试](../backend-engineering-standards/references/testing.md) |
| 表结构、键、字段契约、索引、慢查询、迁移或数据库并发 | [数据库设计规范](../database-design-standards/SKILL.md)按决策选读，查询调优见[查询性能](../database-design-standards/references/query-performance.md) |

变更跨层接口、I/O 契约、事务、外部调用、超时或取消时，确保同时核对 [Context 传播](references/style-context-and-comments.md#context-传播规则)与 [Go 错误链](references/errors-and-observability.md#go-错误链与入口映射)。普通解释、纯格式化或局部查询只取相关小节。

## 交付前自检

架构或后端设计、复杂业务实现、跨层重构按范围核对：DEFAULT 偏离依据、分层与构造器装配、Context 与错误链、关键写入 `RowsAffected`、事务边界与持久化业务拒绝、API 权威契约与兼容验证、架构边界测试。纯文字设计交代实施约束与验证方案，不扩大任务授权。
