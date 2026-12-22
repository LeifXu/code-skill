# Vue 工程验证

- **MUST** 沿用项目 SFC 编译、路由、store、样式和测试配置，以及已采用的 Vue Test Utils、Vitest、Jest 或浏览器测试工具和 Vue 主版本配套配置。Vue SFC 的模板类型检查使用仓库已有的 Vue 工具链，例如支持时使用 `vue-tsc`。编译成功只验证相应的编译步骤。
- **DEFAULT** 通过实际渲染的组件验证用户输入、可见结果、公开事件和 slot 行为。依赖路由或 store 的交互保留相应真实上下文，边界 I/O 可使用可控制时序的替身。按框架调度等待 DOM 更新和相应异步结果。避免依赖内部 ref 值或只断言快照。
- **MUST** 有竞态风险时覆盖快速切换、导航后退、路由参数切换、取消、迟到响应及错误恢复。改动样式或布局时，在实际页面和相关视口验证受影响的状态，必要时检查键盘交互和实际渲染。能证明组件行为的测试与浏览器页面验证分别记录。
- **OPT-IN** 视觉回归基线只在项目维护该机制时更新。

Vue 3 资料见 [Vue 测试指南](https://vuejs.org/guide/scaling-up/testing.html)、[Vue TypeScript 工具](https://vuejs.org/guide/typescript/overview.html)、[Vue Test Utils v2](https://test-utils.vuejs.org/)。Vue 2 使用项目已采用且兼容的工具，例如 [Vue Test Utils v1](https://v1.test-utils.vuejs.org/)。
