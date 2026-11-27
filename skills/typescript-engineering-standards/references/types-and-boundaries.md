# TypeScript 类型与运行时边界

- **DEFAULT** 局部值优先推导。稳定的导出接口、容易漂移的返回值和需要约束的跨包边界用显式类型。可扩展对象契约可用 `interface`，联合、元组或类型组合用 `type`，普通对象类型两者均可表达，沿用项目约定。只有输入、输出或多个值确实关联时引入泛型。能用直观对象和联合表达的约束，避免用复杂条件类型编码。
- **DEFAULT** 多态状态优先用可辨识联合，按共同的字面量字段收窄。需要穷尽时用 `never` 检查剩余分支。对外协议是否接受新枚举值由实际契约决定，先验证边界，再在内部做穷尽检查。区分缺少属性、`undefined` 和 `null`，保留有意义的 `0`、空串或 `false`。
- **MUST** 外部输入、HTTP 响应、反序列化数据和无可信类型的 SDK 输出在实际信任边界从 `unknown` 开始，按数据形状和语义验证。用守卫、解析函数或项目采用的校验器建立内部类型。类型声明、类型断言和非空断言均不会验证或转换数据。只在不变量有独立证据时局部断言，避免双重断言和用 `!` 掩盖缺失分支。
- **MUST** 将 `any` 限定在无法合理建模的互操作或已有迁移边界，否则它会把检查缺口带给下游。自定义类型谓词必须匹配真实检查，避免断言调用方期待的形状却漏检关键字段。

官方资料见 [类型与断言](https://www.typescriptlang.org/docs/handbook/2/everyday-types.html)、[类型收窄](https://www.typescriptlang.org/docs/handbook/2/narrowing.html)、[泛型](https://www.typescriptlang.org/docs/handbook/2/generics.html)。
