# Rust 工具链与测试

- **MUST** 从 `Cargo.toml`、workspace、`rust-toolchain.toml` 或 CI 确认 edition、MSRV（如 `rust-version`）、target 和支持的 feature 组合。保留仓库使用的锁文件策略。需要冻结依赖解析的实际入口可用 `--locked`，库自身的 lockfile 不保证下游采用同一解析。
- **DEFAULT** 按项目配置使用 rustfmt 和 Clippy，保留 lint 管理与例外。简单二进制由 `main` 持有进程入口，复用逻辑进入相应模块，有真实库消费者时再导出稳定 API。确有多个包需要一起构建时用 Cargo workspace 管理共享依赖和配置。
- **MUST** 判断 feature 在项目实际 resolver、目标及依赖图中的合并效果。按真实可支持的组合验证，不能用一次 `--all-features` 证明默认、最小或平台特定组合。新增 feature 默认按可叠加能力设计，涉及依赖解析或工具链变化时先核对兼容面。
- **DEFAULT** 模块单测覆盖内部不变量，集成测试从库公开 API 或实际二进制入口执行，文档测试验证可运行示例。并发测试优先用通道、屏障或可控时钟触发顺序，避免依赖固定睡眠。验证需说明实际运行的目标、feature 及测试种类。

官方资料见 [Cargo workspaces](https://doc.rust-lang.org/cargo/reference/workspaces.html)、[Cargo features](https://doc.rust-lang.org/cargo/reference/features.html)、[rust-version](https://doc.rust-lang.org/cargo/reference/rust-version.html)、[cargo test](https://doc.rust-lang.org/cargo/commands/cargo-test.html)。
