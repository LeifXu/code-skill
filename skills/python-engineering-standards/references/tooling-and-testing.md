# Python 工具链与测试

## uv 与 Python 版本

- **MUST** 使用 `pyproject.toml` 管理项目元数据、`[project].requires-python`、依赖和开发依赖组。 `requires-python` 是支持范围。 `.python-version` 指定 uv 在项目中优先选择的版本。实际执行的解释器由 uv 选择并应与范围及 CI、部署一致，必要时用 `uv run python --version` 核实。 `uv.lock` 记录依赖解析结果，不能代替解释器或兼容范围声明。
- **MUST** 用 uv 管理项目依赖、Python 和虚拟环境。应用项目将 `uv.lock` 纳入版本管理并与声明同步。运行入口、测试及工程工具优先用 `uv run`，避免误用系统环境。CI 需拒绝隐式更新或陈旧锁文件时用 `uv sync --locked` 或 `uv run --locked`。库对消费者公布的依赖范围仍由项目元数据定义。
- **DEFAULT** 新项目查 Python 官方发布页确认当时最新正式稳定版，核对依赖、发布产物和部署平台支持后选用。最新稳定版存在实际阻碍时选择兼容的正式版并记录原因。
- **MUST** 维护既有项目时核对项目声明、`.python-version`、锁文件、CI 与部署入口。沿用实际 Python 版本及兼容范围。历史项目使用其他环境或依赖管理方式时，按其现有命令执行，迁移或升级须明确授权。

| 任务 | uv 命令举例 |
| --- | --- |
| 初始化 | `uv init` |
| 安装并选择已核对的 Python 版本 | `uv python install <版本>`、`uv python pin <版本>` |
| 增删项目和开发依赖 | `uv add <依赖>`、`uv add --dev <依赖>`、`uv remove <依赖>` |
| 更新依赖解析与同步环境 | `uv lock`、`uv sync` |
| 在项目环境运行 | `uv run python <脚本>`、`uv run pytest`、`uv run ruff check .` |

## 测试与静态检查

- **DEFAULT** Ruff、pytest 和类型检查工具按项目配置运行。Ruff 的目标版本与项目兼容范围一致，mypy 或 Pyright 的配置覆盖实际模块。pytest 用小范围 fixture 和参数化管理资源及边界。既有 unittest 与其他项目工具可继续维护。异步测试用实际采用的插件和事件循环作用域。
- **MUST** 普通 Service 测试通过构造器或显式参数注入替身，验证调用方能观察的结果。需要补丁时在被测模块查找依赖的位置应用，测试结束恢复环境和配置。运行时测试、Lint、类型检查与打包分别报告，执行范围按变更影响决定。

官方资料见 [Python 正式发布](https://www.python.org/downloads/)、[uv 项目管理](https://docs.astral.sh/uv/guides/projects/)、[uv Python 版本](https://docs.astral.sh/uv/concepts/python-versions/)、[uv 锁定与同步](https://docs.astral.sh/uv/concepts/projects/sync/)、[Ruff 配置](https://docs.astral.sh/ruff/configuration/)、[pytest fixture](https://docs.pytest.org/en/stable/how-to/fixtures.html)。
