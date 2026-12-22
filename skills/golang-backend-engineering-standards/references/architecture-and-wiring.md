# 架构、包依赖与启动装配

默认的 Gin + Go 分层、目录、依赖方向和启动装配。项目已采用相近分层时，新增代码落在对应层，保持 `controller / service / storage / common` 边界清晰。本节「Go 包与依赖方向」是分层约束的唯一来源，其他文件引用而不重述。

## 默认选型与参考目录

- **DEFAULT** HTTP 用 Gin；持久化用 GORM（已有 `sqlx` / `sqlc` 沿用）；配置集中在 `config`；日志集中在 `logger`；依赖装配集中在 `initialize`；共享启动依赖集中在 `global`。

```text
main.go
config/config.go
global/global.go
initialize/{enter.go,gorm.go,redis.go,services.go,router.go}
common/{e/code.go,retcode/retcode.go}
logger/log.go
middleware/{request_id.go,access_log.go,recovery.go}
internal/
  router/{admin/,webhook/}
  controller/{account/,payout/,webhook/}
  service/account_service.go
  storage/account_storage.go
  assembler/account_assembler.go
  dto/account_dto.go
  do/account_do.go
  model/account_model.go
  integration/<provider>/
  telemetry/metrics.go
```

## Go 包与依赖方向

按[服务边界](../../backend-engineering-standards/references/service-boundaries.md)分配职责。默认调用方向为 `router → controller → service → storage`，包依赖方向由消费方接口决定：

- **Controller**：接收接口 DTO，通过本包定义的 Service 接口发起调用，直接或经 assembler 显式生成响应 DTO。禁止直接访问 Storage、Model、SQL 或 ORM。
- **Service**：只接收业务参数，使用本包按用例定义的最小 Storage 或 Client 接口。禁止依赖 Gin、SQL、持久化 Model 或具体 Storage，也不返回 HTTP 响应。
- **Storage**：可导入 Model 与 DO，负责 SQL、ORM、锁、批量写入细节及对象转换，屏蔽底层实现，不承担响应、错误文案或入口诊断职责；禁止依赖接口 DTO。不得用同一结构体同时充当 HTTP 入参、业务对象及数据库模型。
- **公共组件与全局句柄**：`common/e`、`common/retcode`、`logger` 和 `global` 用于稳定的公共能力；单一领域的枚举和业务规则留在所属领域。采用 `global.DB`、`global.Redis` 等启动期句柄时，读写限于 `initialize` 或基础设施实现层，Controller 禁止直接取用。

## 启动装配与外部基础设施

- 连接与配置放在 `initialize/`、`config/`；第三方适配器放在 `internal/integration`，基础设施不依赖 Gin Controller。
- 新项目默认由 `main.go` 进入 `initialize/enter.go`，依次加载配置、初始化 logger、建立 DB/Redis/外部 Client、创建 Storage、构造 Service，最后在 `initialize/router.go` 装配 Controller 和 Router。已有项目沿用其装配点。
- 通过构造器显式列出依赖，初始化失败尽早返回；**禁止**用 `init()` 隐式建立数据库连接。Storage 构造器返回具体类型，Service 与 Controller 在消费处按用例定义接口：

```go
func NewAccountService(accounts AccountReader) *AccountService
func NewAccountRouter(service accountcontroller.Service) *AccountRouter
```

- 按[外部适配与资源边界](../../backend-engineering-standards/references/service-boundaries.md#依赖与资源)统一外部 Client 的超时、重试、鉴权、日志和错误转换，消费方接口只暴露用例所需能力。
