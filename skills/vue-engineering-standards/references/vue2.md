# Vue 2 历史项目维护

本参考仅用于已有 Vue 2 项目的兼容维护。开始时先查锁文件和构建配置，确认 Vue、SFC 编译器、Vue Router、状态库、构建工具和组件库的实际版本。

- **MUST** Vue 2.6 若已采用 `@vue/composition-api`，按兼容插件及项目写法维护。Vue 2.7 内建 Composition API 仍使用 Vue 2 getter/setter。使用 `<script setup>` 或编译器宏前核对 Vue 2.7 项目编译支持。按 Vue 2 实际 API 处理侦听清理和响应式行为。
- **DEFAULT** 沿用已用的 Options API 或 Composition API。Options API 继续用 `data`、`methods`、`computed`、`watch` 和既有生命周期钩子。需要改动 mixin 时核对选项合并、钩子及重复声明的实际行为。保持现有组件职责和项目结构。
- **MUST** 遵循 Vue 2 的响应式限制。预先声明根数据属性，已响应的嵌套对象新增属性时按需用 `Vue.set` / `this.$set`，数组索引更新用 `splice` 或 set。数组长度直接赋值和对象属性直接增删可能不会触发更新。
- **MUST** 保持现有 prop、事件、slot 和 `v-model` 契约。Vue 2 自定义组件的默认 `v-model` 使用 `value` / `input`，实际组件可用 `model` 选项改变。按 Options API 的销毁钩子清理资源，维护 Vue Router 3 时使用其接口和守卫语义。
- **MUST** 采用项目已有的 Vuex、Vue Router、组件库等实际 API。项目已采用 Pinia 时使用支持该 Vue 版本的版本，Pinia 3 只支持 Vue 3。升级 Vue、Vue Router、Vuex、Pinia、构建工具或组件库，以及整项目迁移，均须单独获得明确授权。

复用[状态归属](state-and-routing.md#状态归属)、[路由与请求](state-and-routing.md#路由与请求)中的通用原则及[工程验证](testing.md)，框架实现以本参考与实际版本为准。

官方资料见 [Vue 2 响应式](https://v2.vuejs.org/v2/guide/reactivity.html)、[Vue 2.7 迁移说明](https://v2.vuejs.org/v2/guide/migration-vue-2-7.html)、[Composition API 插件](https://github.com/vuejs/composition-api)、[Vue 2 Mixins](https://v2.vuejs.org/v2/guide/mixins.html)、[Vue 2 自定义事件](https://v2.vuejs.org/v2/guide/components-custom-events.html)、[Vue Router 3](https://v3.router.vuejs.org/)、[Pinia 版本兼容](https://pinia.vuejs.org/cookbook/migration-v2-v3.html)。
