# Vue 2 历史项目维护

- **MUST** 核对 Vue 2 的具体版本、SFC 编译器、Vue Router 和状态库。沿用项目 Options API 或已采用的 Composition API。Vue 2.7 内建 Composition API 仍基于 Vue 2 的 getter/setter，较早版本只有在项目采用相应插件时使用它。校对项目编译支持后才使用 Vue 2.7 的 `<script setup>`。Vue 3 的宏、侦听清理和代理语义不可直接套用。
- **MUST** 遵循 Vue 2 的响应式限制。预先声明根数据属性，已响应的嵌套对象新增属性时按需用 `Vue.set` / `this.$set`，数组索引更新用 `splice` 或 set。数组长度直接赋值和对象属性直接增删可能不会触发更新。
- **MUST** 保持现有 prop、事件、slot 和 `v-model` 契约。Vue 2 自定义组件的默认 `v-model` 使用 `value` / `input`，实际组件可用 `model` 选项改变。按 Options API 的销毁钩子清理资源，维护 Vue Router 3 时使用其接口和守卫语义。
- **DEFAULT** 让修复沿用已有组件结构、状态库及锁定版本。Pinia 3 只支持 Vue 3，Vue 2 既有 Pinia 采用兼容的 2.x 版本，既有 Vuex 按项目维护。验证真实交互仍按[工程验证](testing.md)选择证据，Vue 2 使用与其版本匹配的工具。

官方资料见 [Vue 2 响应式](https://v2.vuejs.org/v2/guide/reactivity.html)、[Vue 2.7 迁移说明](https://v2.vuejs.org/v2/guide/migration-vue-2-7.html)、[Vue 2 自定义事件](https://v2.vuejs.org/v2/guide/components-custom-events.html)、[Vue Router 3](https://v3.router.vuejs.org/)、[Pinia 版本兼容](https://pinia.vuejs.org/cookbook/migration-v2-v3.html)。
