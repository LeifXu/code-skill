# Tailwind Integration

Check the project's installed Tailwind version and existing theme setup first:

- **Tailwind v4 (CSS-first)**: Import via `@import "tailwindcss";` and expose utility-generating design tokens in `@theme { ... }` (see [Tailwind v4 theme variables](https://tailwindcss.com/docs/theme)).
- **Tailwind v3 (v3.3+ TypeScript config)**: Define CSS variables under `@layer base` and map them in `tailwind.config.ts` with `darkMode: ['class']`. Keep existing compatibility setups intact unless migration is requested.

## Channel Variables & Opacity Modifiers (v3 / shadcn Pattern)

Store bare color channels (e.g., space-separated HSL) so Tailwind opacity modifiers (`bg-primary/50`, `text-primary/80`) compose cleanly:

```css
@tailwind base;
@tailwind components;
@tailwind utilities;

@layer base {
  :root {
    --background: 0 0% 100%;
    --foreground: 222 47% 11%;
    --primary: 217 91% 60%;
    --primary-foreground: 0 0% 100%;
    --secondary: 220 14% 96%;
    --secondary-foreground: 222 47% 11%;
    --muted: 220 14% 96%;
    --muted-foreground: 220 9% 46%;
    --accent: 220 14% 96%;
    --accent-foreground: 222 47% 11%;
    --destructive: 0 84% 60%;
    --destructive-foreground: 0 0% 100%;
    --border: 220 13% 91%;
    --input: 220 13% 91%;
    --ring: 217 91% 60%;
    --radius: 0.5rem;
  }
  .dark {
    --background: 222 47% 4%;
    --foreground: 210 40% 98%;
    --secondary: 217 33% 17%;
    --secondary-foreground: 210 40% 98%;
    --muted: 217 33% 17%;
    --muted-foreground: 215 20% 65%;
    --accent: 217 33% 17%;
    --accent-foreground: 210 40% 98%;
    --destructive: 0 62% 30%;
    --border: 217 33% 17%;
    --input: 217 33% 17%;
  }
}
```

## Mapping Tokens in `tailwind.config.ts`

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
        secondary: { DEFAULT: 'hsl(var(--secondary))', foreground: 'hsl(var(--secondary-foreground))' },
        muted: { DEFAULT: 'hsl(var(--muted))', foreground: 'hsl(var(--muted-foreground))' },
        accent: { DEFAULT: 'hsl(var(--accent))', foreground: 'hsl(var(--accent-foreground))' },
        destructive: { DEFAULT: 'hsl(var(--destructive))', foreground: 'hsl(var(--destructive-foreground))' },
        card: { DEFAULT: 'hsl(var(--card))', foreground: 'hsl(var(--card-foreground))' },
        border: 'hsl(var(--border))',
        input: 'hsl(var(--input))',
        ring: 'hsl(var(--ring))',
      },
      spacing: { section: 'var(--spacing-section)', component: 'var(--spacing-component)' },
      borderRadius: { lg: 'var(--radius)', md: 'calc(var(--radius) - 2px)', sm: 'calc(var(--radius) - 4px)' },
      transitionDuration: { fast: '150ms', normal: '200ms', slow: '300ms' },
    },
  },
} satisfies Config
```

This variable naming and HSL convention aligns directly with `shadcn/ui` (`npx shadcn@latest init/add`) and supports toggling `.dark` on `document.documentElement` (seeded from `prefers-color-scheme: dark` when no user preference is saved).
