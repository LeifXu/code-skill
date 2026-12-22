# Token Architecture

| Layer | Role | Examples | Changes when |
|-------|------|----------|--------------|
| Primitive | Raw, context-free scales | `--color-blue-600`, `--space-4` | Rarely |
| Semantic | Purpose aliases | `--color-primary`, `--spacing-section` | Theme or brand switch |
| Component | Scoped component values | `--button-bg`, `--card-padding` | Per-component tuning |

- **Naming**: `--{category}-{item}-{variant}-{state}`, e.g. `--color-primary-hover`, `--button-secondary-bg`.
- **References**: component code reads only semantic or component tokens. Component color tokens alias semantic tokens (so themes propagate); dimension tokens may alias primitives.
- **Format**: JSON sources follow W3C DTCG (`{"$value": "#2563EB", "$type": "color"}`) as in [design-tokens-starter.json](../templates/design-tokens-starter.json). CSS lives in `tokens/{primitives,semantic,components,index}.css` or one file grouped by layer comments.
- **Migrating flat tokens** (`--button-primary-bg: #2563EB`): move raw values into primitives, alias intent in semantic, point component tokens at semantic.

## Primitives

Default to the Tailwind scales (spacing on a 4px base, font sizes `xs`–`5xl`, line heights, weights, tracking, radius `none`–`full`, shadows `sm`–`2xl` in low-opacity black) unless the project or brand defines its own. Project-specific decisions to record explicitly:

- **Color ramps**: neutral `50`–`950`, brand primary `50`–`900`, status primitives (green, yellow, red, blue at `500`/`600`).
- **Motion**: `--duration-fast` 150ms, `--duration-normal` 200ms, `--duration-slow` 300ms.
- **Z-index layers**: `dropdown` 1000, `sticky` 1100, `modal` 1200, `popover` 1300, `tooltip` 1400.

## Semantic Tokens & Dark Mode

- **Surfaces**: `background`, `card`, `popover`, each with `-foreground`.
- **Intents**: `primary`, `secondary`, `muted`, `accent`, `destructive`, plus status `success`, `warning`, `error`, `info`; each with `-foreground`, interactive ones with `-hover` / `-active`. `destructive` styles actions that delete or cannot be undone; `error` styles validation and status feedback. They may share a primitive but stay separate tokens. Projects on `shadcn/ui` keep its `destructive` variant names.
- **Controls**: `border`, `input`, `ring`, `--ring-width: 2px`, `--ring-offset: 2px`, `--opacity-disabled: 0.5`.
- **Spacing and type roles**: `component-{xs,sm,DEFAULT,lg}`, `section-{sm,DEFAULT,lg}`, `page-{x,y}`; `heading-{DEFAULT,lg,xl}`, `body-{sm,DEFAULT,lg}`, `label`, `caption`.
- **Dark mode**: override only semantic tokens under `.dark`; components adapt without duplicate selectors.

```css
:root {
  --color-background: var(--color-gray-50);
  --color-foreground: var(--color-gray-900);
  --color-primary: var(--color-blue-600);
  --color-primary-foreground: #ffffff;
}
.dark {
  --color-background: var(--color-gray-950);
  --color-foreground: var(--color-gray-50);
}
```
