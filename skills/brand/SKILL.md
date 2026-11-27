---
name: brand
description: Brand voice, visual identity, messaging frameworks, asset management, brand consistency. Activate for branded content, tone of voice, marketing assets, brand compliance, style guides.
metadata:
  author: claudekit
  version: "1.0.0"
---

# Brand

Brand identity, voice, messaging, asset management, and consistency frameworks.

## Responsibility and scope

Own brand identity, voice and brand consistency. Shared token architecture and component rules belong to `design-system`; page layout and interaction belong to UI skills. Use existing brand guidance directly when it suffices; do not require every design task to run this workflow.
A brand review is read-only unless edits are requested. Update or synchronize only the artifacts covered by the task and compatible with the project's conventions; do not create or overwrite a token system automatically.
Resolve bundled scripts relative to this skill's directory, and run project-reading scripts from the intended project root after inspecting their inputs and outputs.

## When to Use

- Brand voice definition and content tone guidance
- Visual identity standards and style guide development
- Messaging framework creation
- Brand consistency review and audit
- Asset organization, naming, and approval
- Color palette management and typography specs

## Quick Start

Run these commands from the project root. Set `brand_dir` to the directory containing this loaded `SKILL.md`. For the current shared installation:

```bash
brand_dir="$HOME/.agents/skills/brand"
```

**Inject brand context into prompts:**
```bash
node "$brand_dir/scripts/inject-brand-context.cjs"
node "$brand_dir/scripts/inject-brand-context.cjs" --json
```

**Validate an asset:**
```bash
node "$brand_dir/scripts/validate-asset.cjs" "assets/logos/logo.svg"
```

**Show the brand palette or get extraction instructions for an image:**
```bash
node "$brand_dir/scripts/extract-colors.cjs" --palette
node "$brand_dir/scripts/extract-colors.cjs" "assets/logos/logo.svg"
```

## Brand updates

For a requested brand change, follow [Update brand guidance](references/update.md). Synchronize dependent tokens only when the requested scope includes them and the project uses a compatible format.

## References

| Topic | File |
|-------|------|
| Voice Framework | `references/voice-framework.md` |
| Visual Identity | `references/visual-identity.md` |
| Messaging | `references/messaging-framework.md` |
| Consistency | `references/consistency-checklist.md` |
| Guidelines Template | `references/brand-guideline-template.md` |
| Asset Organization | `references/asset-organization.md` |
| Color Management | `references/color-palette-management.md` |
| Typography | `references/typography-specifications.md` |
| Logo Usage | `references/logo-usage-rules.md` |
| Approval Checklist | `references/approval-checklist.md` |

## Scripts

| Script | Purpose |
|--------|---------|
| `scripts/inject-brand-context.cjs` | Extract brand context for prompt injection |
| `scripts/sync-brand-to-tokens.cjs` | Sync brand-guidelines.md → design-tokens.json/css |
| `scripts/validate-asset.cjs` | Validate asset naming, size, format |
| `scripts/extract-colors.cjs` | Show the brand palette and instructions for comparing image colors |

## Templates

| Template | Purpose |
|----------|---------|
| `templates/brand-guidelines-starter.md` | Complete starter template for new brands |

## Routing

For a review or focused question, choose the relevant reference from the user's intent. Ask only for material missing information.
