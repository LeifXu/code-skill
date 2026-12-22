# Go 风格、Context 与分层注释

## 格式化、命名与代码组织

- **格式化**：统一使用 `gofmt`、`goimports` 并保持 LF 换行，不手工维护对齐细节。
- **命名**：包名短、小写、无下划线；导出名与方法名表达业务语义和动作（如 `GetByAccountNo`、`CreatePayout`），接口以能力命名（如 `AccountReader`），避免 `CommonUtil`、`DoSomething`、`HandleData`。
- **结构与抽象**：单文件围绕单一主题，相关类型与行为就近放置，避免超大 `service.go` 或 `controller.go`。优先具体类型，不为假设扩展预先抽象多层接口；接口归属见[启动装配](architecture-and-wiring.md#启动装配与外部基础设施)。

## Context 传播规则

- 涉及 I/O 的公开方法均以 `ctx context.Context` 作为首个参数；禁止将 `context.Context` 存入结构体，禁止将业务入参塞进 `context`。请求标识等横切值的 key 使用不导出的具名类型，不用字符串或内置类型。
- HTTP 入口从请求取得 Context 透传给 Service、Storage 和外部 Client。已有上游 Context 时沿用它或其派生值，避免用 `context.Background()` 切断取消链。
- 需要更短超时时从上游 Context 派生并及时调用取消函数释放资源；取消与超时按 [Go 错误链](errors-and-observability.md#go-错误链与入口映射)传递识别。

## 分层公开入口与枚举注释

包注释说明该包在分层中的职责；导出类型、函数、方法使用紧邻声明的 Go 文档注释并以标识符名称起句，落实[重要契约说明](../../backend-engineering-standards/references/api-and-errors.md#输入输出与字段)。接口与实现语义一致时，调用契约写在接口方法，具体实现只补独有限制。

| 声明 | 注释应回答的问题 |
| --- | --- |
| Controller / Handler | 提供什么资源或动作、参数来源（path/query/header/body）、委托用例及返回单条或分页；字段清单引用[权威契约](http-and-api.md#类型字段与契约源) |
| Job / Webhook Handler | 触发用例、可重试范围；Webhook 注明验签原始报文、重复投递处理及外部契约来源 |
| 应用 Service | 主要用例、调用先后顺序（如校验→事务→通知）及失败时可能已发生的副作用 |
| 领域规则 / 策略 / 实体 | 允许的输入与状态、返回值及失败条件，尤其是跨用例复用规则 |
| 存储接口 / Storage | 关键过滤条件、未命中语义（如 `found=false, err=nil`）、锁或一致性前提、版本冲突与事务要求 |
| 跨层基础设施 / 外部 Client | 每个导出方法说明能力、前提、外部副作用、返回值和可识别错误；写入注明幂等与重试条件 |

- **对外 DTO**：单条及分页条目 DTO 类型注释说明业务用途；字段注释说明含义、单位及缺省/null/空串语义，字符串时间给出与契约一致的示例（如 `2026-04-18T09:30:00.123Z`）。同一协议约束只维护一份权威定义。
- **业务枚举**：使用具名类型（如 `TaskStatus`）说明与数据库或 API 的映射关系；新增或修改的业务枚举逐项注释常量业务含义（覆盖持久化值、API 值、状态机与跨层能力）。提供 `ParseTaskStatus` 等解析函数时说明空值与未知值的错误行为。
