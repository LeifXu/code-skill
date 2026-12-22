# Visual Identity: Color, Typography, Logo & Imagery

## Color

| Role | Count | Visual weight | Use |
|------|-------|---------------|-----|
| Primary | 1–2 | ~60% | Primary CTAs, key focal elements |
| Secondary | 1–2 | ~30% | Supporting visuals, secondary surfaces |
| Accent | 1 | ~10% | Highlights, interactive accents |
| Neutral | 3–5 steps | — | Backgrounds, text (near-black such as `#0F172A`–`#1F2937`, not `#000`), borders |
| Semantic | 4 | — | Success, warning, error, info; status meaning only, never decoration |

- At most 2–3 hues within one component; off-palette colors ≤20% of photographic or illustrative assets.

## Typography

- Define `--font-heading`, `--font-body`, `--font-mono` with system fallbacks (`system-ui, -apple-system, sans-serif` / `monospace`).
- Brand owns families, the weight set (typically `400` body, `500` nav/links, `600` subheads/buttons, `700` display) and any signature treatment (e.g. `-0.02em` display tracking, `+0.05em` uppercase labels). Avoid weights below `400` at small sizes.
- The numeric type scale lives in tokens; the starter template records one for documentation.

## Logo

- **Variants**: `full-horizontal` (headers, docs), `stacked` (square spaces), `icon` (favicons, app icons), `wordmark`; each in full color (light surfaces), reversed/white (primary or dark surfaces), and monochrome dark/light.
- **Clear space**: ≥ 1× the mark's height on all sides.
- **Minimum width**: digital 120px full / 24px icon; print 35mm full / 10mm icon. Common targets: favicon 32px, Apple touch 180px, social avatar 300–400px.
- **Formats**: SVG for web (transparent PNG fallback); PDF/EPS for print.
- **Never**: stretch, rotate, recolor outside approved variants, add gradients/shadows/strokes/opacity, crop, rearrange, or place on low-contrast busy imagery.
- **Co-branding**: equal optical height, full clear space for both marks, neutral hairline divider side by side, each brand's own colorway.

## Imagery & Icons

Document lighting, subject matter and color treatment for photography; palette and stroke weight for illustration; one icon style (`outlined` / `filled` / `duotone`) with a fixed grid (16–24px), stroke weight and corner radius.
