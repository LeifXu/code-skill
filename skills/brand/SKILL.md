---
name: brand
description: Brand voice, visual identity, messaging frameworks, asset management, brand consistency. Activate for branded content, tone of voice, marketing assets, asset naming and approval, brand palette and typography specs, brand compliance, style guides.
metadata:
  author: claudekit
  version: "1.0.0"
---

# Brand

## Responsibility & Scope

Own brand identity, voice and brand consistency. Shared token architecture and component rules belong to `design-system`; page layout and interaction belong to UI skills. Use existing project brand guidance directly when it suffices; do not require every design task to run this workflow.

A brand review is read-only unless edits are requested. Update or synchronize only the artifacts covered by the task and compatible with the project's conventions; do not create or overwrite a token system or impose `docs/brand-guidelines.md` / `.assets/` directories automatically. Choose only the reference matching the task:

| Topic | File |
|-------|------|
| Voice traits, context tone & messaging hierarchy | [voice-and-messaging.md](references/voice-and-messaging.md) |
| Color palette, typography, logo rules & imagery | [visual-identity.md](references/visual-identity.md) |
| Asset naming/manifest, consistency audit & approval | [assets-and-compliance.md](references/assets-and-compliance.md) |
| Requested brand updates & token sync rules | [update.md](references/update.md) |
| Starter brand guidelines template | [brand-guidelines-starter.md](templates/brand-guidelines-starter.md) |

## Scripts

When `node` is available in `PATH` and the project uses compatible files, run from the project root after checking script inputs/outputs (`brand_dir="$HOME/.agents/skills/brand"`):

```bash
node "$brand_dir/scripts/inject-brand-context.cjs" [--json]          # extract brand context from guidelines
node "$brand_dir/scripts/validate-asset.cjs" "assets/logos/logo.svg" # check asset naming, size, format, manifest
node "$brand_dir/scripts/extract-colors.cjs" --palette               # list palette hexes, or pass image path
node "$brand_dir/scripts/sync-brand-to-tokens.cjs" --dry-run         # preview guidelines → tokens sync; drop --dry-run only when authorized
```

If `node` is unavailable, read guidelines and validate assets directly; do not install Node or alter the environment.
