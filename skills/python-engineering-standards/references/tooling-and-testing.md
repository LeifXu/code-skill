# Python 工具链与测试

- **MUST** 从实际执行入口核对 Python、虚拟环境和依赖。复用项目 CI 使用的命令、包管理器和锁文件格式。声明与锁文件同步更新，并验证目标 Python 或平台的适用性。区分可发布库对消费者声明的兼容范围与项目自身可复现的开发或部署环境。
- **DEFAULT** 新的可安装项目通过 `pyproject.toml` 管理项目及构建元数据，选择项目级虚拟环境。应用在发布或 CI 输入中锁定解析结果。用项目选定的格式化、Lint 和类型检查工具分别验证各自负责的内容。既有 `requirements`、构建或测试配置随项目维护。
- **OPT-IN** 项目采用 uv 时维护 `uv.lock`，需要阻止隐式更新及检查过期锁文件的 CI 路径使用 `uv sync --locked`。采用 Ruff 时以项目配置运行检查和格式化，确保规则和 Python 目标一致。mypy、Pyright 等按项目采用，验证命令基于配置覆盖实际模块。
- **DEFAULT** 采用 pytest 的项目用小范围 fixture 管理资源，用参数化表达相同契约的边界。使用 unittest 等既有框架的项目延续现有方式。异步 fixture 和测试用项目选定的插件及循环作用域。替身应改在被测模块实际查找依赖的位置，临时目录、环境变量修改和补丁应在案例结束后清理。
- **MUST** 运行时行为测试与 Ruff、类型检查或打包验证分别记录。依赖框架注册、驱动或数据库事务语义的效果，用实际入口和隔离依赖验证。

官方资料见 [pyproject.toml](https://packaging.python.org/en/latest/guides/writing-pyproject-toml/)、[uv 锁定与同步](https://docs.astral.sh/uv/concepts/projects/sync/)、[Ruff 配置](https://docs.astral.sh/ruff/configuration/)、[pytest fixture](https://docs.pytest.org/en/stable/how-to/fixtures.html)。
