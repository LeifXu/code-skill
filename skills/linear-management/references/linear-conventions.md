# Linear Conventions

## Task Planning

- 区分事实、假设及待确认事项。
- 任务应有明确目标、实施范围及可验证的验收标准。
- 按实际交付边界拆分，避免过度拆解；可独立实施和验收的子任务使用 Sub-issues。
- 使用原生任务关系表达依赖和阻塞。

## Assignee

- 新建任务及子任务默认分配给当前 Linear 授权用户；用户指定其他负责人或要求不分配时，以用户指令为准。
- 更新已有任务时保留原负责人，除非用户明确要求修改。
- 通过 MCP 确定用户身份；无法确认时报告限制，不擅自分配。

## Labels

遵循实际标签组的互斥规则。

- Type（必填，单选）：Bug、Feature、Improvement、Refactor、Research、Maintenance、Documentation
- Area（推荐填写）：Frontend、Backend、Database、Infrastructure、Integration、Business
- Concern（按需填写）：Security、Performance、Reliability、Tech Debt

## Priority

根据业务影响、紧迫程度及依赖关系判断：

- Urgent / P0：需要立即处理的严重问题。
- High / P1：核心需求、关键交付及重要阻塞。
- Medium / P2：常规开发、修复及改进。
- Low / P3：非关键优化。
- No priority：尚未评估。

## Issue Status

- Backlog · 待规划：新收集，尚未完成评估或规划。
- Todo · 待处理：已确认需要实施。
- In Progress · 进行中：已实际开始分析、设计、开发或实施；验收不通过时返回此状态。
- In Review · 待验收：实施完成，等待审核、测试或业务验收；开发完成不等于验收完成。
- On Hold · 已暂停：等待条件满足后恢复，须记录暂停原因及恢复条件。
- Done · 已完成：已满足验收标准。
- Canceled · 已取消：确定不再实施。
- Duplicate · 重复任务：统一在原任务中跟进。

## Project Status

Backlog · 待规划、Planned · 已规划、In Progress · 进行中、On Hold · 已暂停、In Review · 待验收、Completed · 已完成、Canceled · 已取消

## Issue Templates

Feature Request、Bug Report、Technical Improvement、Research & Analysis、Operations & Maintenance

优先复用现有模板；MCP 不支持直接使用时，按对应模板的结构组织描述。

## Issue Description

按任务复杂度选择必要章节，不填充无关内容：业务背景、任务目标、实施范围、业务规则、技术方案、验收标准、风险与依赖、最新有效结论。
