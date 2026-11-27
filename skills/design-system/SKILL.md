---
name: design-system
description: Define and maintain design tokens, themes and reusable component specifications. Use for token architecture, CSS variables, component states and design-to-code handoff. Individual page layout and interaction belong to UI skills; presentation creation is outside this skill.
license: MIT
metadata:
  author: claudekit
  version: "1.0.0"
---

# Design System

Token architecture, component specifications and systematic design.

## When to Use

- Design token creation
- Component state definitions
- CSS variable systems
- Spacing/typography scales
- Design-to-code handoff
- Tailwind theme configuration

## Token Architecture

Read `references/token-architecture.md` when creating or changing token structure; focused edits need only the relevant reference.

### Three-Layer Structure

```
Primitive (raw values)
       ↓
Semantic (purpose aliases)
       ↓
Component (component-specific)
```

**Example:**
```css
/* Primitive */
--color-blue-600: #2563EB;

/* Semantic */
--color-primary: var(--color-blue-600);

/* Component */
--button-bg: var(--color-primary);
```

## Quick Start

**Generate tokens:**
```bash
node scripts/generate-tokens.cjs --config tokens.json -o tokens.css
```

**Validate usage:**
```bash
node scripts/validate-tokens.cjs --dir src/
```

## References

| Topic | File |
|-------|------|
| Token Architecture | `references/token-architecture.md` |
| Primitive Tokens | `references/primitive-tokens.md` |
| Semantic Tokens | `references/semantic-tokens.md` |
| Component Tokens | `references/component-tokens.md` |
| Component Specs | `references/component-specs.md` |
| States & Variants | `references/states-and-variants.md` |
| Tailwind Integration | `references/tailwind-integration.md` |

## Component Spec Pattern

| Property | Default | Hover | Active | Disabled |
|----------|---------|-------|--------|----------|
| Background | primary | primary-dark | primary-darker | muted |
| Text | white | white | white | muted-fg |
| Border | none | none | none | muted-border |
| Shadow | sm | md | none | none |

## Scripts

| Script | Purpose |
|--------|---------|
| `generate-tokens.cjs` | Generate CSS from JSON token config |
| `validate-tokens.cjs` | Check for hardcoded values in code |

## Templates

| Template | Purpose |
|----------|---------|
| `design-tokens-starter.json` | Starter JSON with three-layer structure |

## Integration

**With brand:** Extract primitives from brand colors/typography
**Tailwind integration:** Map component tokens to the project's Tailwind configuration.

Brand supplies established identity; this skill encodes it in tokens and component rules. Read existing project guidance directly; no other skill or named agent is required.
Presentation creation is outside this skill; do not execute a presentation workflow here.
For a single page or component bug, use existing tokens and avoid generating a new design system.

## Validation and scope

Preserve project token conventions unless the task requires changing them. Choose affected token or component checks; do not scan the entire source tree for a local edit without a reason.
Preview affected visual states using the existing development page when available. Build or type-check only for relevant pipeline or type changes, explicit requests or applicable project requirements; success does not validate appearance.
Keep recommendations distinct from defects and do not force arbitrary token conversions onto unrelated code.

