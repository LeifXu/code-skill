# Update brand guidance

Use only for a requested brand change. Derive colors, typography, voice and scope from the user and existing project guidance; ask only for consequential missing choices.

1. Find the project's actual source of brand truth and authorized outputs. Do not impose `docs/brand-guidelines.md` or `assets/design-tokens.*` on a project using other conventions.
2. Apply the requested identity or voice changes, preserving unrelated decisions.
3. If synchronization is in scope, check compatibility and preview the bundled script as described below. A brand review stays read-only.
4. Verify affected brand values and their rendered use where relevant. Pure visual validation normally uses the existing preview, not a production build. Report actual checks and limitations.
5. Summarize the brand decisions and changed artifacts. Do not install dependencies, generate sample images or invoke other skills as compulsory completion steps.

The script reads colors from `docs/brand-guidelines.md` and creates or updates `assets/design-tokens.json` in the project root. It also rewrites the brand label and color references and removes the old coral, purple and mint keys. Check that these changes fit the project. CSS generation uses the sibling `design-system/scripts/generate-tokens.cjs` and targets `assets/design-tokens.css`.

From the project root, set `brand_dir` to the installed directory containing the [brand SKILL.md](../SKILL.md), then preview:

```bash
node "$brand_dir/scripts/sync-brand-to-tokens.cjs" --dry-run
```

The dry run prints extracted colors and a truncated primitive palette. Check the input roles and intended JSON and CSS changes before running the same command without `--dry-run`. Only apply it when those writes are authorized. Verify both outputs afterward if CSS is required, since a missing or failed generator can leave only the JSON updated.
