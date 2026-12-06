---
name: design-system
description: Define and maintain design tokens, themes and reusable component specifications. Use for token architecture, CSS variables, spacing and typography scales, Tailwind theme mapping, component states and design-to-code handoff. Individual page layout and interaction belong to UI skills; presentation creation is outside this skill.
license: MIT
metadata:
  author: claudekit
  version: "1.0.0"
---

# Design System

Tokens follow three layers: primitive (raw values) → semantic (purpose aliases) → component (component-specific). Read only the reference matching the current task:

| Topic | File |
|-------|------|
| Three-layer architecture, primitive scales, semantic & dark mode, component tokens | [token-architecture.md](references/token-architecture.md) |
| Component variants, sizes, anatomy, interactive states & accessibility | [components-and-states.md](references/components-and-states.md) |
| Tailwind v3/v4 theme mapping & channel variables | [tailwind-integration.md](references/tailwind-integration.md) |
| Starter three-layer W3C DTCG JSON | [design-tokens-starter.json](templates/design-tokens-starter.json) |

## Scripts

When `node` is available in `PATH`, run from the project root (`ds_dir="$HOME/.agents/skills/design-system"`):

```bash
node "$ds_dir/scripts/generate-tokens.cjs" --config tokens.json -o tokens.css   # JSON config → CSS (--format tailwind for Tailwind)
node "$ds_dir/scripts/validate-tokens.cjs" --dir src/                           # report hardcoded values
```

If `node` is unavailable, inspect and author token files directly; do not install Node or modify the environment.

## Scope & Validation

Brand supplies established identity; this skill encodes it in tokens and component rules. Read existing project guidance directly; for a single page or component bug, use existing tokens rather than generating a new design system. Presentation creation is outside this skill.

Preserve project token conventions unless changing them is requested. Scope checks to affected tokens or components rather than scanning the entire source tree without cause. Preview affected visual states on the existing development page when available; run builds or type checks only when required by the pipeline, project or user. Keep optional recommendations distinct from defects.
