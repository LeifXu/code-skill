# Tokio 运行时与任务

- **MUST** 核对 Tokio 版本及启用的 runtime、time、sync 等功能。复用应用运行时与项目定时、信道和关停方式，避免在普通异步调用链再次建立阻塞入口。用 `tokio::spawn` 时满足其 `Send + 'static` 要求，`spawn_local` 只在设置相应本地运行上下文时用。
- **MUST** 管理 `JoinHandle` 或 `JoinSet` 的生命周期。丢弃 `JoinHandle` 会分离任务，需停止时使用协作关闭或明确 abort，再等待退出并处理 join 错误。用 `select!` 或超时时，检查失败分支及被取消的 Future 能否安全在下一轮重建。
- **DEFAULT** 用 `spawn_blocking` 承接有限的阻塞工作，CPU 密集批量任务控制并行度或使用专用执行资源。已开始的 `spawn_blocking` 任务无法靠 abort 停止，关停超时也只停止等待。需要及时退出时为工作本身提供终止信号和边界。
- **DEFAULT** 临界区不跨 `await` 时可优先评估短作用域的同步锁，竞争严重时仍会阻塞执行线程。异步锁适用于确需跨等待独占的 I/O 资源，有明确单一所有者时可用任务加通道编排。
- **OPT-IN** 采用 tokio-util 等配套组件时，按项目已有关闭信号管理任务，再验证信号、退出顺序和等待范围。

官方资料见 [Tokio task](https://docs.rs/tokio/latest/tokio/task/index.html)、[JoinHandle](https://docs.rs/tokio/latest/tokio/task/struct.JoinHandle.html)、[spawn_blocking](https://docs.rs/tokio/latest/tokio/task/fn.spawn_blocking.html)、[select](https://tokio.rs/tokio/tutorial/select)、[Mutex](https://docs.rs/tokio/latest/tokio/sync/struct.Mutex.html)。
