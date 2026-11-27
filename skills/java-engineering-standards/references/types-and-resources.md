# Java 类型、异常与资源

## 类型与包

- **DEFAULT** 命名沿用项目和 Java 生态惯例，包名小写，类型用 UpperCamelCase，方法和局部变量用 lowerCamelCase，常量用 UPPER_SNAKE_CASE。格式由项目配置管理。按实际职责组织包及可见性，避免无行为差异的包装和仅为每个类配一个接口。优先组合，继承应保持可替换契约。
- **DEFAULT** 用泛型保留元素和返回值约束，避免原始类型和无依据的 unchecked cast。按顺序、重复元素、键和值等契约选择集合。值对象优先不可变。可变对象和集合跨边界时明确所有者、是否复制及调用方的修改能力。只读包装不能使底层数据或其元素变为不可变。
- **MUST** 表达 `null` 与空集合的契约，避免混淆正常无结果和异常。适用版本下用 `Optional` 表达方法返回的正常缺失，避免让 `Optional` 本身为 null，及在未确认存在时直接 `get()`。持久化或序列化类型先确认框架映射能力。
- **MUST** 实现 `equals` 时保证相等关系及 `hashCode` 契约，比较等价字段并协调继承。散列集合中的键不得改变决定相等与散列的状态。

## 异常与资源

- **DEFAULT** Checked Exception 用于调用方可明确处置且契约需显式暴露的失败，Unchecked Exception 适合违反前置条件或按应用边界统一处理的失败。已有接口和框架语义优先。技术异常在有语义的边界转换，保留 cause。
- **MUST** 只捕获当前层能恢复、转换、清理或报告的异常。避免空 catch 或返回会让调用方误认成功的值。捕获 `InterruptedException` 后按契约向上抛出，或恢复中断标记并尽快退出。
- **MUST** 对由当前代码拥有的流、JDBC 资源和 `AutoCloseable` 优先用 try-with-resources，按项目 JDK 选择语法。池、客户端和执行器按生命周期关闭。借用的连接或框架管理资源依其装配方式归还，避免自行关闭共享实例。必要时从受抑制异常了解关闭失败。

官方资料见 [Object 契约](https://docs.oracle.com/javase/8/docs/api/java/lang/Object.html)、[Optional](https://docs.oracle.com/javase/8/docs/api/java/util/Optional.html)、[try-with-resources](https://docs.oracle.com/javase/tutorial/essential/exceptions/tryResourceClose.html)。
