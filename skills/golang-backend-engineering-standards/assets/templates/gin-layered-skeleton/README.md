# Gin Layered Skeleton

这是一个按本 Skill 默认分层方式组织的最小骨架模板。

主要结构：

- `main.go` 作为启动入口
- `initialize/` 负责全局初始化和路由装配
- `common/` 负责统一错误码和响应结构
- `global/` 保存启动期初始化出的全局依赖
- `middleware/` 负责 request_id、访问日志、recovery
- `internal/router` + `internal/controller` 作为接口层
- `internal/service` 作为业务层
- `internal/storage` 作为存储层
- `internal/assembler` 负责将业务结果转换为响应 DTO，Storage 内部完成 Model 到 DO 的转换
- `internal/dto`、`internal/do`、`internal/model` 明确边界

账户 Service 定义 `AccountReader` 接口，`initialize` 注入 Storage 的具体实现。示例 Storage 返回演示账户。

骨架 `go.mod` 的 `go 1.25.0` 是当前依赖要求的最低版本；复制到项目时以项目已声明的 Go 版本为准，没有声明时再按 SKILL 选用版本。

在本目录执行 `go test ./...` 运行快速测试，包括账户接口契约、Service 编排与架构边界检查。

订单用例使用精简的测试表演示两个写操作共用一个事务。生产表的主键、版本、时间和字段约束按目标引擎的[数据库设计规范](../../../../database-design-standards/SKILL.md)确认。将已连接的 GORM 数据库传给 `initialize.NewOrderService(db)`，再调用 `Create(ctx, orderNo)`。订单示例通过 Service 调用，账户查询仍可使用演示数据启动。

[事务集成测试](initialize/orders_integration_test.go)在临时 SQLite 文件中建表，验证提交与回滚。在已启用 CGO 并安装 C 编译器的环境中运行 `go test -tags=integration ./initialize -run TestCreateOrderTransaction`。
