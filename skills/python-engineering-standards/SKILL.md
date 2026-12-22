---
name: python-engineering-standards
description: 设计、实现、重构或测试 Python 脚本、数据处理、工具、库和服务时使用。按任务查阅语言、uv 工具链、FastAPI Web/API 后端和 asyncmy MySQL/MariaDB 持久化规范。
---

# Python 工程规范

**MUST** 在适用范围内遵守。**DEFAULT** 是新项目或新实现的默认规则，偏离须有依据。**OPT-IN** 仅在项目明确采用时生效。

- **MUST** 新建项目（及已采用 uv 的项目）用 `pyproject.toml` 声明版本范围和依赖，用 uv 管理 Python、虚拟环境和依赖。**DEFAULT** 新项目选最新且依赖支持的 Python 正式稳定版。
- **MUST** 新建 Web/API 后端用 FastAPI、Pydantic，显式注入服务、持久化组件、资源和客户端。MySQL/MariaDB 用 asyncmy 和参数化原生 SQL，保持无 ORM。
- **MUST** 既有项目遵循 Python 兼容范围、技术栈和公开契约。工具链、框架、驱动或架构迁移须明确授权。

优先沿用项目工具链和配置。按变更范围选用 `ruff check --no-fix` 检查代码、`ruff format --check` 检查格式、`pyright` 检查类型。

## 按任务选读

已读条款直接复用。普通脚本仅选所需语言及工具链条款，简单 Handler 按改动选读。

- 脚本或语言变更从[模块、类型与异常](references/code-and-types.md)选读「模块与导入」「类型与模型」「异常」。新项目、配置、版本及依赖管理读[工具链](references/tooling-and-testing.md#uv-与-python-版本)。
- FastAPI 路由或装配读[框架规范](references/frameworks/fastapi.md)的「HTTP 绑定与依赖解析」，涉及资源时加读「资源作用域与事务」。新增或变更接口契约读[通用 API 与错误](../backend-engineering-standards/references/api-and-errors.md)，FastAPI 同读「验证」。
- **MUST** 设计或变更 FastAPI 装配、Service、Repository 或其他跨组件依赖时，读[普通 Python 显式依赖注入](references/code-and-types.md#显式依赖注入)。
- asyncmy 按影响选读[驱动规范](references/database/asyncmy.md)的「连接池、连接与 Cursor」「SQL 与结果」「事务与异常清理」。关键写入须读「SQL 与结果」。涉及并发、取消或资源所有权读[异步与资源](references/concurrency-and-resources.md)。
- 后端按需读[服务边界与事务](../backend-engineering-standards/references/service-boundaries.md)的「用例与协议」「依赖与资源」，涉及事务须读「原子性」。日志与故障排查读[可观测性](../backend-engineering-standards/references/observability.md)。字段、关系、查询性能、迁移及数据库并发用[数据库设计规范](../database-design-standards/SKILL.md)。
- 测试或静态检查读[Python 测试](references/tooling-and-testing.md#测试与静态检查)，按需补读[通用行为测试](../backend-engineering-standards/references/testing.md)及相关框架或驱动的「验证」。

## 交付前自检

**MUST** Python 架构、后端设计及涉及跨组件、事务或接口契约等较复杂的实现交付前，确认已读适用条款、选型与版本符合规范，DEFAULT 偏离有据。按任务核对入口装配、普通 Python 注入与 FastAPI 边界；事务、autocommit、提交与回滚、关键写入结果及连接生命周期；API 权威契约、输入校验、错误映射和实际路由的绑定、OpenAPI 与响应验证。纯文字设计应在方案中体现适用的实施约束和验证方式，不因此扩大执行范围，自检不触发代码生成、文件修改或测试。无需另附自检报告。
