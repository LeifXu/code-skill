# Visual Identity: Color, Typography, Logo & Imagery

Follow existing project brand assets and tokens first; delegate CSS/Tailwind token architecture to `design-system`.

## Color System

- **Palette Hierarchy & Target Balance**:
  - **Primary (1–2 colors, ~60–70% visual weight)**: Main brand color for primary CTAs, key focal elements, and supporting primary shade.
  - **Secondary / Accent (2–3 colors, ~20–30% secondary, ~5–10% accent)**: Highlights, secondary visuals, interactive accents.
  - **Neutrals (3–5 steps)**: Page/surface backgrounds, primary/secondary/muted text (prefer `#0F172A`–`#1F2937` over pure `#000000`), borders/dividers.
  - **Semantic (4 roles)**: Success, Warning, Error, Info — reserved strictly for status meaning, never decoration.
- **Contrast & Discipline**: Meet WCAG 2.1 AA (**≥ 4.5:1** normal text, **≥ 3:1** large text and UI components; AAA is **7:1 / 4.5:1**). Avoid >2–3 hues inside one component, never convey state by color alone, and keep off-brand colors within explicit tolerance (≤20% in photographic/illustrative assets).
- **Palette Extraction**: When `node` is available, use the [brand scripts](../SKILL.md#scripts) (`extract-colors.cjs --palette` to read hex values from Primary/Secondary/Neutral/Semantic sections, or pass an image path and sample colors with an available image tool).

## Typography

- **Roles**: Define `--font-heading`, `--font-body`, and `--font-mono` with system fallbacks (`system-ui, -apple-system, sans-serif` / `monospace`).
- **Scale & Hierarchy (16px / 1rem base, ~1.25 ratio)**:
  - Desktop → Mobile: `H1` 48px→32px (`700`, lh `1.15–1.2`), `H2` 36px→24px (`600`, lh `1.25`), `H3` 28px→20px (`600`, lh `1.3`), `H4` 24px→18px (`600`, lh `1.35`), `Body` 16px (`400`, lh `1.5–1.6`), `Small` 14px (`400`, lh `1.45–1.5`), `Caption` 12px (`400`, lh `1.4`).
  - Weights: `400` body, `500` links/nav, `600` subheadings/buttons, `700` display/H1; avoid `<400` at small sizes.
  - Tracking & Measure: Slight negative tracking (`-0.02em`) only on Display; `0` on headings/body; `+0.05em` if short uppercase labels are part of the brand. Constrain body measure to **65–75ch** (`80–100ch` for code); left-align body copy (avoid justified text and long all-caps passages).

## Logo Usage

- **Variants**: Maintain `full-horizontal` (headers, docs), `stacked` (square spaces), `icon` (favicons, app icons, tight spaces), and `wordmark` across four color modes: **Full Color** (light surfaces), **Reversed/White** (brand primary or dark `#333`+ surfaces), and **Monochrome Dark/Light** (single-ink contexts).
- **Clear Space & Minimum Size**:
  - Clear space around all sides **≥ `1×` height of the logo mark**.
  - Digital minimum width: **120px** full logo (`100–200px` typical header/footer), **24px** favicon (`32px` UI icon, `180px` Apple touch, `300–400px` social avatars). Print minimum width: **35mm** full logo, **10mm** icon.
  - Formats: **SVG** primary for web (PNG transparent fallback), **PDF/EPS** vector for print.
- **Prohibitions**: Never stretch/compress, rotate, recolor outside approved variants, apply gradients/drop shadows/strokes/opacity, crop, rearrange elements, or place over low-contrast busy imagery.
- **Co-branding**: Match visual weight (equal optical height), keep full clear space for both marks, separate with a neutral hairline divider when side-by-side, and preserve each brand's approved colorway.

## Imagery, Illustration & Icons

Document consistent lighting, subject matter, and color treatment for photography; palette restrictions and stroke weight for illustrations; and a single style (`outlined` / `filled` / `duotone`), grid (`16–24px`), stroke weight, and corner radius for icons.
