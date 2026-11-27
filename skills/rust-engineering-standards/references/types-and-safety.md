# Rust 类型、错误与安全

## 所有权与类型

- **DEFAULT** 只读取时借用 `&str`、`&[T]` 或 `&T`，独占修改时借用 `&mut T`，需要保存或转交生命周期时接收所有权。优先利用生命周期省略，只有要表达输入和输出借用的关联时再写显式参数。为真实的独立所有权使用 `clone`，因借用冲突而重复 clone 前先检查所有者和借用作用域。
- **DEFAULT** `struct` 聚合有意义的数据，`enum` 表达互斥状态或错误，使用私有字段及构造函数保护需要维持的不变量。Trait 抽象真实能力。泛型及 `impl Trait` 适合编译期已知的实现，`dyn Trait` 适用于确有运行时多态或异构集合的场景，检查 dyn compatibility。能用具体类型表达时保持简单。

## 失败语义

- **MUST** 正常缺失以 `Option` 表达，可恢复失败用 `Result` 或项目已有的显式错误契约。用 `?` 传播，补充调用方能据以处置的上下文并保留 `Error::source` 链。外部输入、I/O 和并发失败不能用 `unwrap`、`expect` 或 `panic!` 代替错误处理。
- **DEFAULT** 库暴露调用方能匹配和处置的错误类型，应用可在运行边界组合原因并确定退出或报告方式。测试断言、明确的内部不变量及文档化的失败即退出入口可以使用 panic 类操作。对不变量说明成立依据，不能通过 `expect` 消除潜在的正常失败。
- **OPT-IN** 项目采用错误派生或应用错误聚合 crate 后沿用其分工，保留已有公开错误契约。

## 资源与 unsafe

- **MUST** 用作用域和 RAII 管理文件、锁、连接及外部资源。明确释放时点，`Drop` 适合尽力回收。需要观察 flush/关闭错误或进行异步收尾时，经显式操作完成。避免在 Drop 中引入难以控制的阻塞和 panic。
- **MUST** 需要底层能力且已有安全抽象无法满足时，将 `unsafe` 限在最小边界。每个块说明成立的 `SAFETY` 前提，公共 unsafe API 在 `# Safety` 说明调用者义务。逐项检查可触达输入和全部路径上的别名、生命周期、初始化、线程及 FFI 不变量，验证应覆盖依赖这些条件的边界。工具可辅助发现问题，健全性仍须审阅实现及安全接口。

官方资料见 [所有权](https://doc.rust-lang.org/book/ch04-00-understanding-ownership.html)、[Trait 对象](https://doc.rust-lang.org/book/ch18-02-trait-objects.html)、[错误处理](https://doc.rust-lang.org/book/ch09-00-error-handling.html)、[Drop](https://doc.rust-lang.org/std/ops/trait.Drop.html)、[未定义行为](https://doc.rust-lang.org/reference/behavior-considered-undefined.html)。
