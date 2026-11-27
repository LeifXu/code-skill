# TypeScript 配置与验证

- **DEFAULT** 新项目启用 `strict`。按实际运行或构建环境匹配 `target`、`lib`、`module`、`moduleResolution`，避免让服务端代码因误加 DOM 声明通过检查。已有项目沿用配置，局部修复无需迁移 JavaScript 或全量收紧类型设置。
- **OPT-IN** 按项目需要采用 `noUncheckedIndexedAccess`、`exactOptionalPropertyTypes` 或类型断言测试。启用后同步检查数组、字典索引、可选属性和消费方的兼容性。这些选项需要单独配置，不能仅凭 `strict` 已开启推断。
- **MUST** 保留仓库使用的 npm、pnpm 或其他包管理器及锁文件，执行包和 CI 的正式脚本。使用 ESLint 查语义或惯用法，Prettier 或项目现有工具负责格式，保留对应配置。有类型信息的 Lint 规则应确认使用实际项目的 tsconfig。
- **MUST** 把运行时测试、类型检查与产物验证分开确认。使用项目的 Vitest、Jest 等运行失败分支与真实入口，选择符合运行环境的测试配置。若测试或 bundler 只转译，另跑项目类型检查，例如应用适用的 `tsc --noEmit`。共享库按影响核对声明及编译产物能被目标消费者实际加载。

官方资料见 [TSConfig](https://www.typescriptlang.org/tsconfig/)、[strict](https://www.typescriptlang.org/tsconfig/strict.html)、[Vitest 类型测试](https://vitest.dev/guide/testing-types.html)。
