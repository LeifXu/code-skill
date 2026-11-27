# Java 工具链与测试

- **MUST** 核对 Maven/Gradle wrapper、项目配置、CI JDK 和部署目标。构建 JDK 与目标版本可以不同，确保实际编译同时约束语法、字节码及目标类库。受支持时使用 `--release` 或等效配置。旧版项目必要时用目标 JDK 或已有 API 兼容检查。 `source` 与 `target` 本身无法挡住新 JDK 类库调用，依赖也要兼容目标 JVM。
- **DEFAULT** 沿用 Maven dependency management 或 Gradle 的平台、约束与已有锁定方式，核对实际解析的传递依赖和插件支持。用项目 Formatter、Checkstyle、SpotBugs 或其他已有规则执行机械检查，不据此触发无关格式化或工具切换。
- **DEFAULT** 使用项目 JUnit 版本的生命周期和断言。用 Mockito 或项目现有替身模拟外部依赖，断言可观察结果。框架注册、校验、序列化和事务代理效果用目标应用上下文或实际集成路径验证。
- **MUST** 测试、静态检查和打包分别说明。测试框架与构建插件选择支持实际 JDK 的版本。Java 8 示例使用项目确认兼容的 JUnit、Mockito 和插件版本，不能只按工具名推定兼容。

官方资料见 [Maven 编译 release](https://maven.apache.org/plugins/maven-compiler-plugin/examples/set-compiler-release.html)、[Gradle toolchains](https://docs.gradle.org/current/userguide/toolchains.html)、[JUnit 5 指南](https://docs.junit.org/5.13.4/user-guide/)、[Mockito 版本说明](https://github.com/mockito/mockito#current-version)。
