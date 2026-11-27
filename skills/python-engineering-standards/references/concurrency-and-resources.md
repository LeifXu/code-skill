# Python 异步与资源

- **DEFAULT** 串行逻辑或普通脚本保持同步。高并发 I/O 且依赖有异步接口时考虑 `asyncio`，同步阻塞 I/O 可交给受控线程池。纯 Python CPU 密集任务在常规有 GIL 的 CPython 中优先评估进程池，考虑序列化、启动和进程资源开销。释放 GIL 的库及自由线程构建依实际运行环境判断。
- **MUST** 事件循环内避免执行阻塞 I/O、`time.sleep` 或长时间 CPU 运算。给线程或进程卸载设置适当的并发上限。取消等待线程任务通常无法停止已经开始的工作，底层需要自己的期限或退出信号。只在没有运行中事件循环的同步入口使用 `asyncio.run()`。
- **MUST** 每个启动的任务有明确负责人，确保结果或异常被接收、退出可等待。用 `try/finally` 做清理，捕获 `CancelledError` 处理清理后继续传播。超时应覆盖实际调用，核对取消完成前是否还有副作用。
- **DEFAULT** Python 3.11+ 同一工作单元中的子任务优先用 `TaskGroup`，利用退出等待和故障时取消同组任务的语义。在旧版或不同故障隔离需求下，显式追踪任务。使用 `gather` 时根据其异常传播语义负责剩余任务，不能假定一个失败就取消其他任务。期限使用版本支持的 `asyncio.timeout` 或 `wait_for`，按 API 的取消与等待语义安放捕获点。
- **MUST** 创建文件、连接、客户端或临时资源的一方负责关闭，或者明确交给能保证清理的生命周期。优先使用 `with`、`async with`，资源数动态且可能部分获取时使用 `ExitStack` 或 `AsyncExitStack`。流式迭代和后台任务持有资源时，释放时间覆盖实际消费过程。

官方资料见 [asyncio 任务、取消和线程卸载](https://docs.python.org/3/library/asyncio-task.html)、[contextlib](https://docs.python.org/3/library/contextlib.html)。
