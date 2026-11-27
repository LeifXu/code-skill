---
name: vue-engineering-standards
description: 设计、修改、重构或测试 Vue 组件、响应式状态、Composable、路由或前端交互时使用。主要覆盖 Vue 3，并按实际版本处理 Vue 2、状态库和路由兼容性。
---

# Vue 前端工程规范

**MUST** 在适用范围内遵守。**DEFAULT** 用于新项目或新实现，允许有依据的项目差异。**OPT-IN** 仅在项目明确采用时生效。

**MUST** 从锁文件和构建配置辨认 Vue 运行时、SFC 编译器及实际使用的路由、状态库和测试工具版本。**DEFAULT** Vue 3 新 SFC 在项目支持且没有相反约定时采用 Composition API 与 `<script setup>`。Vue 2 和既有 Options API 维护沿用当前实现与项目约定。

| 当前任务 | 查阅 |
| --- | --- |
| Vue 3 组件接口、响应式、副作用与 Composable | [组件与响应式](references/components-and-reactivity.md) |
| 状态所有权、Pinia、Vue Router、异步页面数据 | [状态、路由与请求](references/state-and-routing.md) |
| 组件、交互、页面样式与 SFC 验证 | [工程验证](references/testing.md) |
| Vue 2 兼容行为及 Vue 2.7 差异 | [Vue 2 维护](references/vue2.md) |

类型设计、外部数据的类型边界和 TS 配置按需要选读 [TypeScript 工程规范](../typescript-engineering-standards/SKILL.md)。交互、可访问性和视觉设计走 [UI/UX](../ui-ux-pro-max/SKILL.md)，共享 token 和组件系统走[设计系统](../design-system/SKILL.md)，品牌约束走[品牌](../brand/SKILL.md)，既有界面视觉重整按任务采用 [unslop](../unslop/SKILL.md)。
