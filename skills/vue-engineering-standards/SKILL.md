---
name: vue-engineering-standards
description: 设计、实现、重构或测试 Vue 项目、组件、响应式、状态或前端交互时使用。新项目默认 Vue 3，Vue 2 历史项目先查阅版本对应的维护规范。
---

# Vue 前端工程规范

**MUST** 在适用范围内遵守。**DEFAULT** 用于新项目或新实现，允许有依据的项目差异。**OPT-IN** 仅在项目明确采用时生效。

- **DEFAULT** 新建 Vue 项目使用 Vue 3，沿用其组件、响应式和状态管理惯用法。新 Vue 3 SFC 默认用 Composition API 与 `<script setup>`。既有 Vue 3 Options API 项目可继续沿用当前风格。
- **MUST** 根据实际 Vue 运行时、SFC 编译器及生态依赖版本选择可用 API。Vue 2 先查维护参考，Vue 3 专用实现仅用于相应版本。Vue 及生态依赖的升级或迁移须有明确授权。

| 当前任务 | 查阅 |
| --- | --- |
| 新建 Vue 项目或开发 Vue 3 组件 | 按需查[组件与响应式](references/components-and-reactivity.md)、[状态、路由与请求](references/state-and-routing.md) |
| Vue TypeScript 组件 | 对应 Vue 版本的规则及相关 [TypeScript 工程规范](../typescript-engineering-standards/SKILL.md) |
| Vue 2 历史项目维护 | 先查 [Vue 2 维护](references/vue2.md)，再按该文件查共享条款 |
| 组件与交互测试、页面样式验证 | [工程验证](references/testing.md)，视觉及交互设计按下文路由 |

**MUST** TypeScript 项目的类型设计、外部数据类型边界和 TS 配置遵循表中的 TypeScript 规范。交互、可访问性和视觉设计走 [UI/UX](../ui-ux-pro-max/SKILL.md)，共享 token 和组件系统走[设计系统](../design-system/SKILL.md)，品牌约束走[品牌](../brand/SKILL.md)，既有界面视觉重整按任务采用 [unslop](../unslop/SKILL.md)。
