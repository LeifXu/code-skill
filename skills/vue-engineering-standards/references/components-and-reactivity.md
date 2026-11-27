# Vue 3 组件、响应式与 Composable

本参考适用于 Vue 3。已有 Options API 项目沿用已采用的组件写法，按实际版本选取适用的 API。

## 组件契约

- **DEFAULT** 一个 SFC 表达清楚的界面职责，按独立交互、状态生命周期或真实复用拆分。公开 Props、Emits、Slots 及必要的模板引用接口。事件描述变化和用户意图，slot 传递调用方可用的上下文。只用 `defineExpose` 公开确有调用方的命令式接口。
- **MUST** Props 自上而下传递，子组件通过事件或项目的 `v-model` 契约请求状态更新。对象或数组内部字段同样由状态所有者修改。局部编辑草稿须明确定义从 Props 初始化、外部变更和提交回传的方式。声明并验证原有事件名、载荷和 slot 行为。

## 响应式与副作用

- **DEFAULT** 用 `ref` 容纳单个值或需要整体替换的对象，用 `reactive` 管理保持代理引用的对象。简单派生用无副作用的 `computed`，可枚举触发源的副作用用 `watch`，以同步读取自动收集依赖时用 `watchEffect`。避免用多个 watcher 同步相同事实或用深度监听替代明确的来源。异步 `watchEffect` 只追踪首个 `await` 前读取的依赖。
- **MUST** 从普通 `reactive` 对象解构属性时，如需保留引用关联则使用 `toRef`、`toRefs` 或 getter。Vue 3.5+ 的 Reactive Props Destructure 只在同一 `<script setup>` 中由编译转换。3.4 及以前默认不启用。把 props 交给 `watch` 或 Composable 时传 getter 或适当的 ref，确保消费方能读取变化。
- **MUST** 监听器负责清理前次请求、订阅、定时器或 DOM 事件。Vue 3.5+ 的 `onWatcherCleanup` 在同步回调阶段注册，低版本 Vue 3 使用回调参数 `onCleanup` 或既有停止机制。依赖组件卸载自动停止时，在 `setup` 中同步创建 watcher。异步创建的 watcher 保留停止句柄。需要已更新 DOM 时使用适当的 flush 时机或 `nextTick`。依赖 DOM 的工作在客户端生命周期内执行。

## Composable

- **DEFAULT** 提取独立且可复用的有状态行为，纯数据函数保留为普通工具函数。约定输入值是快照、ref 还是 getter。需要追踪时在 watcher 或 computed 中读取，版本支持时可用 `toValue`。默认返回带命名 ref 的普通对象，便于解构并保留响应性。明确每次调用是否独立、有无共享状态及谁能修改。
- **MUST** 负责建立副作用的 Composable 同时负责取消、解绑或暴露相应清理句柄。只有绑定到真实活动组件或 effect scope 时才依赖对应销毁钩子。

官方资料见 [Props](https://vuejs.org/guide/components/props.html)、[script setup](https://vuejs.org/api/sfc-script-setup.html)、[Watchers](https://vuejs.org/guide/essentials/watchers.html)、[Composables](https://vuejs.org/guide/reusability/composables.html)。
