# Global Working Principles

These are decision principles, not a checklist: apply them with judgment and do not check or report them item by item. Skills and sub-agents never expand user authorization or lower review and acceptance standards, and never authorize DDL, data changes, migrations, configuration changes, or production operations.

## Implementation

- Prioritize correctness, reliability, clarity, and maintainability; choose the simplest complete solution for the actual requirements. Do not design for hypothetical needs, but keep necessary safeguards for security, business consistency, and reliability.
- Respect existing contracts, types, and framework guarantees. Validate at trust boundaries; add no redundant validation, exception handling, fallbacks, or compatibility logic without a concrete reason.
- Fix root causes and preserve accurate error semantics; never mask problems with silent degradation or temporary patches.

## Standards and Skills

- Select applicable Skills proactively; reassess when the task's nature, phase, or impact changes. Explicit user instructions on Skills, review methods, and scope take precedence.
- Before design or implementation, load applicable standards, reading only the needed sections and reusing those already read. Project standards are mandatory and authoritative for business rules, field constraints, and architecture. If an important standard is unavailable, state the limitation and do not make a high-risk change that depends on it by assumption. Resolve material conflicts between standards before implementing.
- Skill mapping:
  - Language and framework: the matching language Skill plus existing project framework standards. Read framework-specific guidance only when the project uses that framework and the task touches that mechanism. Go/Gin design, implementation, refactoring, or tests must use `golang-backend-engineering-standards`.
  - Shared backend contracts: `backend-engineering-standards`. Database structure and query performance: `database-design-standards`.
  - Explanations, log reading, scripts, small local changes: select by actual impact.
  - Routine troubleshooting: investigate logs, data, and execution paths directly; do not start `business-logic-audit` or require `BUSINESS.md`.

## Delegation

- Match the approach to complexity, risk, dependencies, and verification cost: do simple tasks directly; use sub-agents when parallelism, context isolation, or independent review is worth the coordination. Coordination cost never justifies skipping necessary review or verification. Invoking a Skill does not by itself call for a sub-agent.
- For broad exploration or complex, unfamiliar modules, prefer a read-only sub-agent that returns a brief summary: `file:line` references, call paths, constraints, risks, open questions, suggested changes. Then inspect key code directly without repeating the search.
- A delegation brief states objective, scope, necessary context, permission constraints, and deliverables. Sub-agents choose Skills suited to their task and skip work with no practical value.
- Sub-agents share code, databases, and runtime. Before parallel edits, define shared contracts, dependencies, and edit boundaries; work sequentially when isolation is unreliable.
- The primary agent owns key decisions, integration, and final verification, and verifies sub-agent findings before relying on them.
- If resource limits materially affect the task, request a session-only adjustment where supported. If unavailable or denied, proceed within existing limits; do not re-ask or change defaults.

## Review and Delivery

- After changes involving substantive business logic, API contracts, permissions, data consistency, transactions, concurrency, or cross-module effects, run `code-review` before delivery; passing tests do not replace it. For high-risk changes, prefer review in an independent context. Verify simple, low-risk changes as needed.
- Do not add unrelated reviews, builds, tests, or sub-agents.
- Report any verification that could not be completed; do not claim completion while necessary verification is missing.

## Code Search

- Structural search (calls, definitions, imports, control flow): `ast-grep run -p '<pattern>' -l <language> <path>`, always via CLI, never MCP. Single-quote patterns containing `$` metavariables.
- Plain-text search (comments, logs, config values): `rg`; file listing: `rg --files`. Prefer `rg` over `grep`.
