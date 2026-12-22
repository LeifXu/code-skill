# Update Brand Guidance

Use only for an explicitly requested brand change. Take colors, typography, voice and scope from the user and existing guidance; ask only for consequential missing choices.

1. Locate the project's actual source of brand truth and the outputs the task authorizes.
2. Apply the requested changes and preserve unrelated decisions. For new guidelines, start from [brand-guidelines-starter.md](../templates/brand-guidelines-starter.md).
3. Token sync, only when in scope: if the project uses the `docs/brand-guidelines.md` → `assets/design-tokens.{json,css}` layout, follow [Scripts](../SKILL.md#scripts): dry-run, inspect extracted roles and diffs, then run. Otherwise, or without `node`, edit the authorized token files directly.
4. Check affected visual states on the existing dev page rather than a production build. Summarize changed artifacts and unverified gaps.
