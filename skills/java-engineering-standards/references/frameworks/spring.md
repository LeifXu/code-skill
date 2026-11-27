# Spring 与 Spring Boot 实现

## 版本、Bean 与 HTTP

- **MUST** 核对 Boot、Spring Framework、Web 栈和 Bean Validation 版本。Boot 2.7.18 的 JDK 基线为 8，Boot 3.0.0 的基线为 17。以实际版本说明和 BOM/依赖解析为准。选择现有版本适用的 `javax.validation` 或 `jakarta.validation` 等类型。维护 Java 8 不引入 Boot 3 或不兼容依赖。
- **DEFAULT** Bean 必需依赖用构造器注入，使用容器管理的配置和生命周期。单例 Bean 中避免跨请求的可变状态，初始化和销毁按资源拥有者负责。复杂配置使用项目支持的 `@ConfigurationProperties` 方式绑定、校验及记录默认值。
- **DEFAULT** Controller 绑定并校验请求、调用用例和映射返回，应用服务承接编排与事务，持久化组件遵循项目的事务接入。在实际 MVC 或 WebFlux 入口确认 `@Valid`、方法校验和异常类型，使用项目的 `@ControllerAdvice` 或等效机制映射公开错误，避免把容器或存储错误原样返回。

## 声明式事务

- **MUST** 确认事务管理器、资源与代理方式。proxy 模式仅拦截实际经过代理的调用，同一目标对象自调用不会应用该方法上的事务配置。手工 new 的实例及初始化阶段也不能假设代理已生效。方法可见性和 final 的可拦截性受代理类型与 Spring 版本约束。线程绑定的事务不会自动传播至线程池。响应式事务使用相应管理器和 Reactor 上下文。
- **MUST** 核对实际回滚规则。Spring 默认规则一般对 `RuntimeException` 和 `Error` 回滚，checked exception 需规则或框架配置覆盖。捕获并吞掉异常可能让代理看到正常返回，内部参与者已标记 rollback-only 时则可能在外层提交收到 `UnexpectedRollbackException`。通过代理入口验证对应失败最终是否持久化。
- **DEFAULT** `REQUIRED` 适合参与同一物理事务。使用 `REQUIRES_NEW` 需要确有独立提交语义，并核对额外连接与连接池容量。使用 `NESTED` 需要管理器与数据库支持保存点，且业务允许局部回滚。
- **OPT-IN** 已采用 AspectJ weaving、响应式事务或多事务管理器时，按项目实际装配、拦截和上下文验证。测试避免仅凭测试框架的自动回滚来证明应用边界。

官方资料见 [Bean 依赖](https://docs.spring.io/spring-framework/reference/core/beans/dependencies/factory-collaborators.html)、[配置绑定](https://docs.spring.io/spring-boot/reference/features/external-config.html)、[MVC 校验](https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-controller/ann-validation.html)、[事务注解](https://docs.spring.io/spring-framework/reference/data-access/transaction/declarative/annotations.html)、[传播](https://docs.spring.io/spring-framework/reference/data-access/transaction/declarative/tx-propagation.html)、[Boot 2.7.18](https://docs.spring.io/spring-boot/docs/2.7.18/reference/html/getting-started.html)、[Boot 3.0.0](https://docs.spring.io/spring-boot/docs/3.0.0/reference/html/getting-started.html)。
