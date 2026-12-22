---
name: design-system
description: Define and maintain design tokens, themes and reusable component specifications. Use for token architecture, CSS variables, spacing and typography scales, Tailwind theme mapping, component states and design-to-code handoff. Individual page layout and interaction belong to UI skills; presentation creation is outside this skill.
license: MIT
metadata:
  author: claudekit
  version: "1.0.0"
---

# Design System

`brand` decides identity values; this skill encodes them as tokens and reusable component rules; `ui-ux-pro-max` owns page layout, interaction and accessibility thresholds.

- Existing project token names, formats and component APIs take precedence; change conventions only when asked.
- For a single page or component bug, use existing tokens instead of generating a system.
- Scope checks to the affected tokens or components. Preview changed states on the existing dev page; run builds or type checks only when the project or user requires them. Keep optional recommendations separate from defects.

Read only the reference matching the task:

| Topic | File |
|-------|------|
| Three layers, naming, primitive scales, semantic and dark mode, file layout | [token-architecture.md](references/token-architecture.md) |
| Component variants, sizes, anatomy and state styling | [components-and-states.md](references/components-and-states.md) |
| Tailwind v4 / v3 theme mapping | [tailwind-integration.md](references/tailwind-integration.md) |
| Starter three-layer W3C DTCG JSON | [design-tokens-starter.json](templates/design-tokens-starter.json) |

## Scripts

Require `node` in `PATH`; if absent, author token files directly and do not alter the environment. Run from the project root (`ds_dir="$HOME/.agents/skills/design-system"`):

```bash
node "$ds_dir/scripts/generate-tokens.cjs" --config tokens.json -o tokens.css  # DTCG JSON → CSS; --format tailwind prints a v3 colors map
node "$ds_dir/scripts/validate-tokens.cjs" --dir src/                          # report hardcoded colors/sizes; --fix only suggests
```
