# TypeScript 模块与异步

## 模块

- **DEFAULT** 按职责组织模块和共享包，公共入口只导出计划支持的 API。循环依赖优先通过调整共享定义、依赖方向或装配解决。单纯类型依赖用 `import type`，留意值导入带来的运行时求值和副作用。
- **MUST** 按实际加载方决定 ESM 或 CommonJS。Node.js 下核对 `package.json` 的 `type`、`exports`、文件扩展名和实际输出。打包器场景使用其解析约定。TS 能解析路径或别名，并不表示 Node、浏览器和测试运行器能解析同一导入。保持已发布入口及消费者兼容性。共享模块使用目标运行时都有的能力，浏览器 DOM、Node 文件系统等平台 API 放在对应适配处。

## 异步

- **MUST** Promise 的错误由调用方、运行框架或明确管理任务的边界处理。该等的操作使用 `await` 或返回 Promise，需要把 rejection 转成当前 `try/catch` 的异常时在块内 `await`。显式后台任务应有失败处理和必要的退出等待，`void` 本身不会处理 rejection。
- **DEFAULT** 有依赖或必须保持副作用顺序的步骤串行。相互独立且资源容量允许的任务并发执行，批量输入限制并发度。全体成功才可继续时用 `Promise.all`，需要逐项结果时用 `allSettled`。聚合 Promise 提前拒绝时，已启动的任务仍可能运行。
- **MUST** 超时和取消传递给实际支持 `AbortSignal` 的操作，释放定时器和监听器并处理取消结果。用 `Promise.race` 超时只结束等待。使用 `AbortSignal.timeout`、`AbortSignal.any` 前检查部署运行时支持，TS 类型库可见性不能证明可用。没有底层取消时，至少管理结果失效或仍在进行的操作。

官方资料见 [TypeScript 模块参考](https://www.typescriptlang.org/docs/handbook/modules/reference.html)、[Node.js 包入口与解析](https://nodejs.org/api/packages.html)、[ECMAScript Promise](https://tc39.es/ecma262/multipage/control-abstraction-objects.html)、[Node.js AbortSignal](https://nodejs.org/api/globals.html#class-abortsignal)。
