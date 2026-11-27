# Vue 状态、路由与请求

## 状态归属

- **DEFAULT** 组件独享状态放本地，局部兄弟共享提升到最近共同拥有者，子树依赖可用受控的 provide/inject。跨页面的客户端业务状态再评估全局 store。派生展示和过滤条件用 computed 或 getter，保留一处权威来源。
- **MUST** 区分服务端数据及缓存、页面表单或选择状态和全局客户端业务状态。明确谁刷新、何时失效及登出时清理什么。SSR 若共享状态，按实际框架机制隔离请求。

## 路由与请求

- **MUST** 以实际 Vue Router 版本处理参数、查询串及导航结果。外部 URL 参数先解析与校验。前端路由守卫和按钮可见性决定展示及导航体验，真正的鉴权由服务端执行。
- **MUST** 参数、筛选条件或页面切换时，阻止过期请求更新数据和 loading/error 状态，包括迟到的 `finally`。底层支持时使用 `AbortController` 取消请求，必要时用请求序号或身份检查保护当前结果。卸载、失效或 KeepAlive 停用时，按资源生命周期清理请求、订阅和定时器。
- **DEFAULT** 按产品语义明确首次加载、成功有数据、空结果、失败及后台刷新。重试针对当前参数，保留旧数据或显示错误的选择应可被测试。验证导航后退、路由参数切换和乱序返回。

## Vue 3 库适配

- **OPT-IN** Vue 3 项目采用 Pinia 时，store 按业务能力聚合可复用状态、getter 与操作。在解构 state/getters 且需要保留响应性时使用 `storeToRefs`。
- **MUST** Vue Router 4 组件可能在参数变化时复用，按实际组件形式监听所需参数或使用合适的路由更新钩子。避免监听整份 route 对象。

官方资料见 [Pinia 核心概念](https://pinia.vuejs.org/core-concepts/)、[Vue Router Composition API](https://router.vuejs.org/guide/advanced/composition-api.html)、[路由参数与组件复用](https://router.vuejs.org/guide/essentials/dynamic-matching.html)、[路由数据获取](https://router.vuejs.org/guide/advanced/data-fetching.html)。
