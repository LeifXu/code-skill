# Asset Organization, Consistency & Approval

Follow the project's existing asset directory and workflow first. Use the conventions below only when establishing a new marketing/brand asset repository or running a requested brand compliance audit.

## Asset Organization & Metadata (Opt-in Convention)

- **Directory Layout**: Separate raw deliverables under `assets/{designs,banners,logos,videos,infographics,generated/YYYYMMDD}/` (keep `.psd`/`.fig` sources alongside or mirrored, archive retired files to `archived/` rather than deleting, externalize videos >100MB) and optional Git-tracked registry metadata under `.assets/{manifest.json,tags.json,versions/}`.
- **File Naming**: `{type}_{campaign}_{description}_{YYYYMMDD}_{variant}.{ext}` in lowercase/kebab-case (use `evergreen` when non-campaign; one file per variant, e.g., `logo_brand-refresh_horizontal-full_20260401_dark.svg`).
- **Manifest & Tagging**: When `.assets/manifest.json` is used, record `id`, `name`, `type`, `path`, `dimensions`, `fileSize`, `mimeType`, `status` (`draft | review | approved | archived`), `tags` (require `status` + `platform` + `content-type`; optional `format`, `source`), `version`, and `approvedBy`/`approvedAt`.

## Brand Consistency & Asset Approval Checklist

Scope reviews to the artifacts requested; report confirmed violations separately from optional polish.

- **Logo**: Approved variant and colorway for background, clear space (`≥ 1×` mark height), minimum size met (`≥ 120px` full / `24px` icon digital), crisp vector/high-DPI source, zero distortion/effects.
- **Color**: Approved palette only, ~60/30/10 primary/secondary/accent balance, semantic colors reserved for status, WCAG AA contrast (`≥ 4.5:1` text, `≥ 3:1` large text/UI), color never sole indicator.
- **Typography**: Approved heading/body/mono families and weights, clear size hierarchy, comfortable line height (`1.5+` body) and measure (`65–75ch`), clean line breaks.
- **Voice & Messaging**: Matches personality traits and context tone, primary value proposition and differentiators clear, zero prohibited hype/unverified claims, consistent product capitalization/terminology, clear CTA.
- **Imagery, Technical & Legal**: Matches brand photography/illustration style, alt text provided, optimized format/dimensions/file size for target channel (web, email `<1MB`, social), proper licensing/trademark clearance, required disclosures/links intact.
- **Cross-Channel Touchpoints**: Verify alignment across website (nav, hero, product pages, footer), social profiles/templates, email headers/signatures, and sales/product collateral.
