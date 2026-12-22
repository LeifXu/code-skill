# Asset Organization & Brand Compliance

## Asset Conventions (opt-in, for a new brand asset repository)

- **Layout**: deliverables under `assets/{designs,banners,logos,videos,infographics,generated/YYYYMMDD}/`; keep `.psd`/`.fig` sources alongside or mirrored; move retired files to `archived/` instead of deleting; host videos >100MB externally. Optional Git-tracked registry under `.assets/{manifest.json,tags.json,versions/}`.
- **Naming** (enforced by `validate-asset.cjs`): `{type}_{campaign}_{description}_{YYYYMMDD}_{variant}.{ext}`, lowercase kebab-case segments, `evergreen` for non-campaign assets, one file per variant, e.g. `logo_brand-refresh_horizontal-full_20260401_dark.svg`.
- **Manifest entry**: `id`, `name`, `type`, `path`, `dimensions`, `fileSize`, `mimeType`, `status` (`draft | review | approved | archived`), `tags` (required `status`, `platform`, `content-type`; optional `format`, `source`), `version`, `approvedBy`, `approvedAt`.

## Compliance Checklist

Thresholds live in the linked references; cite them only for violations.

- **Logo**: approved variant and colorway for the background; clear space, minimum size, formats and prohibitions per [visual-identity.md](visual-identity.md#logo); crisp vector or high-DPI source.
- **Color**: approved palette and role balance per [visual-identity.md](visual-identity.md#color).
- **Typography**: approved families and weights; clear hierarchy.
- **Voice & messaging**: traits, context tone and quality checks per [voice-and-messaging.md](voice-and-messaging.md); no prohibited terms or unverified claims; consistent product naming; clear CTA.
- **Imagery, technical & legal**: documented imagery style; alt text; format and file size fit the channel (email assets <1MB); licensing and trademark clearance; required disclosures and links intact.
- **Cross-channel**: website (nav, hero, product pages, footer), social profiles and templates, email headers and signatures, sales and product collateral stay aligned.
