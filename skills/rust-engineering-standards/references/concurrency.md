# Rust 并发与异步

- **MUST** 按执行方式核对 `Send` 和 `Sync`。前者表示可跨线程转移，后者表示可跨线程共享引用。`Arc` 管理线程安全的引用计数，内部状态仍须满足线程安全约束。传给跨线程任务的捕获值按所用 API 满足生命周期和类型要求，避免靠无充分安全论证的 `unsafe impl` 绕过限制。
- **DEFAULT** 有较清晰状态所有者时让单一任务管理状态，以消息交互。持续生产的队列按吞吐和容量选择有界通道。短小共享临界区可用 `Mutex`，读写负载确有收益时用 `RwLock`。选择前考虑锁公平性、持有时长和共享数据一致性，确定多把锁的获取顺序。
- **MUST** 避免在异步执行器线程执行阻塞 I/O 或长时间 CPU 运算，按运行时提供的方式卸载并控制并发。同步锁的 guard 在 `await` 前缩小作用域并释放；临界区不跨 `await` 时优先短作用域同步锁。确需跨 `await` 独占资源时用运行时的异步锁，检查等待链路是否可能死锁，限定持有时长和取消影响。
- **MUST** Future 需要被执行器轮询才能推进，创建 Future 与 spawn 任务有不同生命周期。取消或丢弃等待者时，确认实际运行器及 API 是否会停止工作、是否可能丢失部分读取、写入或队列位置。设计退出路径，使任务可被等待并处理错误。跨取消点保护业务不变量。具体任务句柄和取消能力看实际运行时参考。

官方资料见 [Send 与 Sync](https://doc.rust-lang.org/book/ch16-04-extensible-concurrency-sync-and-send.html)、[标准线程](https://doc.rust-lang.org/std/thread/)、[Future](https://doc.rust-lang.org/std/future/trait.Future.html)。
