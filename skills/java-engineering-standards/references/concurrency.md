# Java 并发

- **DEFAULT** 优先用不可变数据或明确的线程归属，真正共享且可变时用锁、原子类或并发集合。通过 `synchronized` 或 `Lock` 维护跨多步的原子操作，显式锁在 `finally` 释放。并发集合的单个方法线程安全不保证读改写组合原子，使用合适的原子操作或更高层同步。`volatile` 可提供可见性，不能让递增或多个字段的变更成为原子操作。
- **MUST** 使用 `ExecutorService` 时明确线程池、队列、拒绝策略、调用者看到的失败及生命周期。区分阻塞 I/O 与计算任务。避免任务等待同一饱和线程池中的子任务。关闭时按应用约定停止接收、等待在途任务并处理超时。Java 8 用 `shutdown`、`awaitTermination` 等显式管理执行器。
- **MUST** `Future.get(timeout,...)` 超时只结束等待，`Future.cancel(true)` 尝试中断，底层工作需配合。 `CompletableFuture.cancel` 表示异常完成，不依赖它中断执行线程。Java 8 项目避免使用随后版本加入的 `orTimeout` 等方法。
- **DEFAULT** `CompletableFuture` 链按依赖关系选择 `thenApply`、`thenCompose` 和多任务组合，处理异常完成。显式指定需要隔离的执行器，尤其是阻塞阶段。避免假定普通回调有固定执行线程或能继承事务等线程绑定上下文。
- **OPT-IN** 仅在 JDK 21+ 且项目采用时使用正式虚拟线程。按每任务线程模型使用并以信号量、池容量等约束稀缺下游资源。先检查目标 JDK 的实际阻塞特性和库兼容，保持 CPU 密集任务的容量约束。

官方资料见 [Java 8 ExecutorService](https://docs.oracle.com/javase/8/docs/api/java/util/concurrent/ExecutorService.html)、[Java 8 CompletableFuture](https://docs.oracle.com/javase/8/docs/api/java/util/concurrent/CompletableFuture.html)、[OpenJDK JEP 444](https://openjdk.org/jeps/444)。
