---
name: brand
description: Brand voice, visual identity, messaging frameworks, asset management, brand consistency. Activate for branded content, tone of voice, marketing assets, asset naming and approval, brand palette and typography specs, brand compliance, style guides.
metadata:
  author: claudekit
  version: "1.0.0"
---

# Brand

Own brand identity, voice and consistency. Token architecture and component specs belong to `design-system`; layout, interaction and accessibility thresholds belong to `ui-ux-pro-max`.

- Existing project brand guidance, assets and directory conventions take precedence over every default in this skill; use it directly when it suffices.
- Reviews are read-only unless edits are requested. Change only the artifacts in scope; never create or overwrite a token system or impose `docs/brand-guidelines.md` / `assets/` / `.assets/` layouts on a project that uses others.
- Report confirmed violations separately from optional polish.

Read only the reference matching the task:

| Topic | File |
|-------|------|
| Voice traits, context tone, messaging hierarchy | [voice-and-messaging.md](references/voice-and-messaging.md) |
| Palette roles, type families, logo rules, imagery | [visual-identity.md](references/visual-identity.md) |
| Asset naming/manifest, consistency audit | [assets-and-compliance.md](references/assets-and-compliance.md) |
| Requested brand changes and token sync | [update.md](references/update.md) |
| New guidelines document (headings are parsed by the scripts; keep them) | [brand-guidelines-starter.md](templates/brand-guidelines-starter.md) |

## Scripts

Require `node` in `PATH`; if absent, work from the files directly and do not alter the environment. Run from the project root after checking inputs and outputs (`brand_dir="$HOME/.agents/skills/brand"`):

```bash
node "$brand_dir/scripts/inject-brand-context.cjs" [--json]          # brand context from docs/brand-guidelines.md
node "$brand_dir/scripts/validate-asset.cjs" "assets/logos/logo.svg" # naming, size, format, manifest entry
node "$brand_dir/scripts/extract-colors.cjs" --palette               # palette hexes by role, or pass an image path
node "$brand_dir/scripts/sync-brand-to-tokens.cjs" --dry-run         # guidelines → assets/design-tokens.{json,css}
```

`sync-brand-to-tokens.cjs` without `--dry-run` rewrites primary/secondary/accent references, sets status colors only from the guidelines' `### Semantic Colors` table, and removes the starter `coral`/`purple`/`mint` keys; run it only when token sync is authorized, and verify both outputs afterward.
