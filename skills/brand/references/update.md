# Update Brand Guidance

Use only for an explicitly requested brand change; a brand review stays read-only. Derive colors, typography, voice and scope from the user and existing project guidance, asking only for consequential missing choices.

1. Locate the project's actual source of brand truth and authorized outputs. Do not impose `docs/brand-guidelines.md` or `assets/design-tokens.*` on a project using other conventions.
2. Apply the requested identity or voice changes while preserving unrelated decisions. When creating new brand guidelines from scratch, use [brand-guidelines-starter.md](../templates/brand-guidelines-starter.md) (structured so `colors.*`, `typography.*`, `voice.*`, and `logo.*` remain machine-readable).
3. If token synchronization is in scope and the project uses the compatible `docs/brand-guidelines.md` → `assets/design-tokens.{json,css}` layout (note: `sync-brand-to-tokens.cjs` rewrites brand color references and removes starter `coral`/`purple`/`mint` keys), preview first when `node` is available:
   ```bash
   brand_dir="$HOME/.agents/skills/brand"
   node "$brand_dir/scripts/sync-brand-to-tokens.cjs" --dry-run
   ```
   Inspect extracted roles and intended changes before running without `--dry-run`, and verify both JSON and CSS outputs afterward. If `node` is unavailable, update authorized token files directly without modifying the environment.
4. Preview affected visual states on the existing development page where applicable rather than running a production build for visual checks. Summarize changed artifacts and any unverified gaps without invoking compulsory extra workflows.
