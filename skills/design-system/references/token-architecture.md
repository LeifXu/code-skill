# Token Architecture & Scales

Follow the project's existing token naming and format first. For new systems, organize tokens into three layers so themes and components evolve independently:

| Layer | Role | Examples | When to Change |
|-------|------|----------|----------------|
| **1. Primitive** | Raw context-free scales | `--color-blue-600`, `--space-4` | Rarely (foundational) |
| **2. Semantic** | Purpose-based aliases | `--color-primary`, `--spacing-section` | Theme switching (light/dark/brand) |
| **3. Component** | Scoped overrides | `--button-bg`, `--card-padding` | Per-component customization |

**Naming convention**: `--{category}-{item}-{variant}-{state}` (e.g., `--color-primary-hover`, `--button-secondary-bg`, `--space-section-sm`). Components consume **semantic** or **component** tokens, never raw primitives directly.

## Layer 1: Primitive Scales

- **Color ramps**: Neutral gray (`50`–`950`), brand primary (`50`–`900`), and status primitives (green `500/600`, yellow `500/600`, red `500/600`, blue `500`).
- **Spacing (4px base)**: `0`, `px` (1px), `0-5` (2px), `1` (4px), `1-5` (6px), `2` (8px), `2-5` (10px), `3` (12px), `3-5` (14px), `4` (16px), `5` (20px), `6` (24px), `7` (28px), `8` (32px), `9` (36px), `10` (40px), `12` (48px), `14` (56px), `16` (64px), `20` (80px), `24` (96px).
- **Typography**:
  - Sizes: `xs` (12px/0.75rem), `sm` (14px), `base` (16px), `lg` (18px), `xl` (20px), `2xl` (24px), `3xl` (30px), `4xl` (36px), `5xl` (48px).
  - Line heights: `none` (1), `tight` (1.25), `snug` (1.375), `normal` (1.5), `relaxed` (1.625), `loose` (2).
  - Weights: `normal` (400), `medium` (500), `semibold` (600), `bold` (700).
  - Tracking: `tighter` (-0.05em), `tight` (-0.025em), `normal` (0), `wide` (0.025em), `wider` (0.05em).
- **Radius**: `none` (0), `sm` (2px), `default` (4px), `md` (6px), `lg` (8px), `xl` (12px), `2xl` (16px), `3xl` (24px), `full` (9999px).
- **Shadows**: `none`, `sm`, `default`, `md`, `lg`, `xl`, `2xl`, `inner` using low-opacity neutral black (`rgb(0 0 0 / 0.05..0.25)`).
- **Motion & Z-index**:
  - Durations: `75ms`, `100ms`, `150ms` (`--duration-fast`), `200ms` (`--duration-normal`), `300ms` (`--duration-slow`), `500ms`, `700ms`, `1000ms`.
  - Z-index: `auto`, `0..50`, `dropdown: 1000`, `sticky: 1100`, `modal: 1200`, `popover: 1300`, `tooltip: 1400`.

## Layer 2: Semantic Tokens & Dark Mode

Pair surface/intent tokens with explicit foreground and state aliases:

- **Surfaces**: `background` / `foreground`, `card` / `card-foreground`, `popover` / `popover-foreground`.
- **Intents**: `primary`, `secondary`, `muted`, `accent`, `destructive` (each with `-foreground`, plus `-hover` / `-active` where interactive), and status (`success`, `warning`, `error`, `info` with `-foreground`).
- **Controls & Layout**: `border`, `input`, `ring` (`--ring-width: 2px`, `--ring-offset: 2px`), `--opacity-disabled: 0.5`; spacing (`component-{xs,sm,DEFAULT,lg}`, `section-{sm,DEFAULT,lg}`, `page-{x,y}`); typography (`heading-{DEFAULT,lg,xl}`, `body-{sm,DEFAULT,lg}`, `label`, `caption`).
- **Dark mode**: Override **only semantic tokens** under `.dark` (e.g., remap `--color-background` to `gray-950`, `--color-card` to `gray-900`, `--color-border` to `gray-800`) so components adapt without selector duplication.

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

## Layer 3: Component Tokens & Organization

Bind component properties to semantic tokens so variants only swap local variables:

- **Button**: `bg`, `fg`, `hover-bg`, `active-bg`, variant overrides (`secondary-*`, `outline-*`, `ghost-*`, `destructive-*`), `padding-{x,y}` (`sm`/`lg`), `radius`, `font-{size,weight}`.
- **Input**: `bg`, `border`, `fg`, `placeholder`, `focus-{border,ring}`, `error-{border,fg}`, `disabled-{bg,fg}`, `padding-{x,y}`, `radius`.
- **Card / Dialog / Alert / Badge / Table**: surface `bg`/`fg`/`border`/`shadow`, spacing (`padding`, `gap`, cell `padding-{x,y}`), `radius`, and `dialog-overlay-bg` / `dialog-max-width`.

Split into `tokens/{primitives,semantic,components,index}.css` or group by layer comments in a single stylesheet. When authoring JSON token sources (e.g., [design-tokens-starter.json](../templates/design-tokens-starter.json)), follow W3C DTCG (`{"$value": "#2563EB", "$type": "color"}`). When migrating flat tokens (`--button-primary-bg: #2563EB`), extract raw values to primitives first, alias intent in semantic, then point component tokens to semantic.
