# Tailwind Integration

Check the installed Tailwind version and existing theme setup first; keep a working setup unless migration is requested. In either version, every semantic variable the theme references must be defined in `:root`.

## Tailwind v4 (CSS-first)

Keep semantic variables as full color values and expose them through `@theme inline`, so utilities resolve the live variable and `.dark` overrides apply. Opacity modifiers (`bg-primary/50`) work on any color format.

```css
@import "tailwindcss";
@custom-variant dark (&:where(.dark, .dark *));

:root {
  --background: oklch(1 0 0);
  --foreground: oklch(0.21 0.03 265);
  --primary: oklch(0.55 0.22 263);
  --primary-foreground: oklch(1 0 0);
  --border: oklch(0.92 0.01 265);
  --ring: var(--primary);
  --radius: 0.5rem;
}
.dark {
  --background: oklch(0.15 0.02 265);
  --foreground: oklch(0.98 0 0);
  --border: oklch(0.3 0.03 265);
}

@theme inline {
  --color-background: var(--background);
  --color-foreground: var(--foreground);
  --color-primary: var(--primary);
  --color-primary-foreground: var(--primary-foreground);
  --color-border: var(--border);
  --color-ring: var(--ring);
  --radius-lg: var(--radius);
  --radius-md: calc(var(--radius) - 2px);
  --radius-sm: calc(var(--radius) - 4px);
}
```

Tokens that only need utilities and never change by theme (durations, z-index, fixed spacing) go directly in `@theme { ... }`.

## Tailwind v3 (`tailwind.config.ts`)

Store bare channels (`--primary: 217 91% 60%;`) under `@layer base` so opacity modifiers compose, and wrap them in the config:

```ts
import type { Config } from 'tailwindcss'

export default {
  darkMode: ['class'],
  content: ['./src/**/*.{ts,tsx,vue,html}'],
  theme: {
    extend: {
      colors: {
        background: 'hsl(var(--background))',
        foreground: 'hsl(var(--foreground))',
        primary: { DEFAULT: 'hsl(var(--primary))', foreground: 'hsl(var(--primary-foreground))' },
        border: 'hsl(var(--border))',
        ring: 'hsl(var(--ring))',
      },
      borderRadius: { lg: 'var(--radius)', md: 'calc(var(--radius) - 2px)', sm: 'calc(var(--radius) - 4px)' },
    },
  },
} satisfies Config
```

Repeat the `{ DEFAULT, foreground }` pair for each semantic intent in [token-architecture.md](token-architecture.md#semantic-tokens--dark-mode). Both patterns match `shadcn/ui` naming. Toggle `.dark` on `document.documentElement`, seeded from `prefers-color-scheme` when no saved preference exists.
