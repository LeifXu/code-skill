# UI guidelines by topic

Each rule appears once; the checklist at the end refers to rules by ID. Apply thresholds in the units and platform context given: pt (Apple), dp (Android), CSS px (web).

### 1. Accessibility (CRITICAL)

- `color-contrast` - Text contrast at least 4.5:1 (large text 3:1) in every supported theme, measured on the actual background; 7:1 for AAA (WCAG)
- `focus-states` - Visible focus rings on interactive elements (2–4px; Apple HIG, MD)
- `alt-text` - Descriptive alt text for meaningful images
- `aria-labels` - aria-label for icon-only buttons; accessibilityLabel in native (Apple HIG)
- `icon-context` - Semantics depend on use: decorative icons beside visible text are hidden from the accessibility tree; meaningful icons need a text alternative; icon controls need an accessible name and applicable selected/pressed/expanded state
- `keyboard-nav` - Tab order matches visual order; full keyboard support (Apple HIG)
- `skip-links` - Skip to main content for keyboard users
- `heading-hierarchy` - Sequential h1→h6, no level skip
- `color-not-only` - Don't convey information or state by color alone; add icon, text, pattern or shape
- `dynamic-type` - Support system text scaling up to the largest supported setting; avoid truncation as text grows (Apple Dynamic Type, MD)
- `reduced-motion` - Respect prefers-reduced-motion; reduce or disable animations, parallax and chart entrances when requested (Apple Reduced Motion API, MD)
- `voiceover-sr` - Meaningful accessibilityLabel/accessibilityHint; screen reader order matches visual order (Apple HIG, MD)
- `escape-routes` - Modals, sheets and multi-step flows offer a clear cancel/back/close; mobile sheets also support swipe-down to dismiss (Apple HIG)
- `keyboard-shortcuts` - Preserve system and a11y shortcuts (Apple HIG)
- `focus-not-obscured` - Sticky UI, overlays, and banners must not hide the keyboard-focused control (WCAG 2.2 AA)
- `focus-not-obscured-enhanced` - Keep the entire focused component visible (WCAG 2.2 AAA)
- `focus-appearance` - Verify focus indicator area and 3:1 state contrast; visible focus alone is not enough (WCAG 2.2 AAA)
- `dragging-alternative` - Every author-controlled drag action needs a single-pointer and keyboard alternative (WCAG 2.2 AA)
- `web-target-size` - Web pointer targets need 24×24 CSS px or a documented exception; do not substitute native units (WCAG 2.2 AA)
- `consistent-help` - Repeated help mechanisms stay in the same relative order across a page set (WCAG 2.2 A)
- `redundant-entry` - Reuse information already supplied in the same process unless re-entry is essential (WCAG 2.2 A)
- `accessible-authentication` - Allow password managers and paste; provide a non-cognitive authentication path (WCAG 2.2 Minimum, AA). The Enhanced AAA criterion is not represented in the dataset
- `auto-rotation-controls` - Carousels and moving content need pause/stop controls and must stop on focus or reduced motion (WAI)
- `contextual-live-badge-updates` - Announce a changed count/status as a complete contextual phrase without moving focus; use one appropriate live/status region and atomic updates only when needed
- `timing-adjustable` - Content that disappears on a timer must not carry the only path to an action; let users extend, pause or dismiss it themselves (WCAG 2.2.1)

### 2. Touch & Interaction (CRITICAL)

- `touch-target-size` - Native targets at least 44×44pt (Apple) / 48×48dp (Material), including inputs and interactive chart elements; extend the hit area beyond visual bounds when the glyph is smaller
- `touch-spacing` - Minimum 8pt/8dp gap between touch targets (Apple HIG, MD)
- `hover-vs-tap` - Use click/tap for primary interactions; don't rely on hover alone
- `cursor-pointer` - Add cursor-pointer to clickable elements (Web)
- `press-feedback` - Visible pressed feedback within 100ms (ripple, highlight, opacity or MD state layers) without changing layout bounds
- `gesture-conflicts` - One primary gesture per region; avoid horizontal swipe on main content and nested tap/drag conflicts
- `standard-gestures` - Use platform standard gestures consistently; don't redefine swipe-back or pinch-zoom (Apple HIG)
- `system-gestures` - Don't block system gestures: Control Center, iOS swipe-back, Android predictive back (HIG, MD)
- `haptic-feedback` - Use haptic for confirmations and important actions; avoid overuse (Apple HIG)
- `gesture-alternative` - Swipe- or pinch-only interactions need visible controls for critical actions
- `safe-area-awareness` - Keep fixed headers, tab bars, CTA bars and primary targets clear of the notch, Dynamic Island, status/navigation bars, gesture indicator and screen edges
- `no-precision-required` - Avoid requiring pixel-perfect taps on small icons or thin edges
- `swipe-clarity` - Swipe actions must show clear affordance or hint (chevron, label, tutorial)
- `drag-threshold` - Use a movement threshold before starting drag to avoid accidental drags

### 3. Performance (HIGH)

For web layout stability, aim for cumulative layout shift (CLS) below 0.1.

- `image-optimization` - Use WebP/AVIF and responsive images (srcset/sizes); `loading="lazy"` for below-the-fold images and heavy media
- `image-dimension` - Declare width/height or use aspect-ratio to prevent layout shift (Core Web Vitals: CLS)
- `font-loading` - Use font-display: swap/optional to avoid invisible text (FOIT); reserve space to reduce layout shift (MD)
- `font-preload` - Preload only critical fonts; avoid overusing preload on every variant
- `critical-css` - Prioritize above-the-fold CSS (inline critical CSS or early-loaded stylesheet)
- `bundle-splitting` - Split code by route/feature and lazy load non-hero components (dynamic import, React Suspense, Next.js dynamic) to reduce initial load and TTI
- `third-party-scripts` - Load third-party scripts async/defer; audit and remove unnecessary ones (MD)
- `reduce-reflows` - Avoid frequent layout reads/writes; batch DOM reads then writes
- `content-jumping` - Reserve space for async content to avoid layout jumps (Core Web Vitals: CLS)
- `virtualize-lists` - Virtualize long lists (roughly 50+ complex items) to improve memory efficiency and scroll performance
- `main-thread-budget` - Keep per-frame work under ~16ms for 60fps; move heavy tasks off main thread (HIG, MD)
- `input-latency` - Keep input latency under ~100ms for taps/scrolls (Material responsiveness standard)
- `debounce-throttle` - Use debounce/throttle for high-frequency events (scroll, resize, input)
- `offline-support` - Provide offline state messaging and basic fallback (PWA / mobile)
- `network-fallback` - Offer degraded modes for slow networks (lower-res images, fewer animations)

### 4. Style Selection (HIGH)

- `style-match` - Match style to product type (use `--design-system` for recommendations)
- `consistency` - Use same style across all pages
- `no-emoji-icons` - Use vector icons from the project's icon set (see [Icons](#icons)), never emoji, for navigation, settings and system controls
- `color-palette-from-product` - Choose palette from product/industry (search `--domain color`)
- `effects-match-style` - Shadows, blur, radius aligned with chosen style (glass / flat / clay etc.)
- `platform-adaptive` - Respect platform idioms (iOS HIG vs Material): navigation, controls, typography, motion
- `state-clarity` - Make hover/pressed/focused/disabled states visually distinct while staying on-style (Material state layers)
- `elevation-consistent` - Use a consistent elevation/shadow scale for cards, sheets, modals; avoid random shadow values
- `dark-mode-pairing` - Design light/dark variants together to keep brand, contrast, and style consistent
- `system-controls` - Prefer native/system controls with proper accessibility roles (`Button`, `Pressable`, platform equivalents) over custom containers; customize only when branding requires it (Apple HIG)
- `blur-purpose` - Use blur to indicate background dismissal (modals, sheets), not as decoration (Apple HIG)
- `primary-action` - Each screen should have only one primary CTA; secondary actions visually subordinate (Apple HIG)

### 5. Layout & Responsive (HIGH)

- `viewport-meta` - width=device-width initial-scale=1 (never disable zoom)
- `mobile-first` - Design mobile-first, then scale up to tablet and desktop
- `breakpoint-consistency` - Use systematic breakpoints (e.g. 375 / 768 / 1024 / 1440); check affected supported sizes and orientations
- `readable-font-size` - Minimum 16px body text on mobile (avoids iOS auto-zoom)
- `line-length-control` - Body text 35–60 characters per line on mobile and 60–75 on desktop; avoid edge-to-edge paragraphs on tablets
- `horizontal-scroll` - No horizontal scroll on mobile; ensure content fits viewport width
- `spacing-scale` - Use a 4/8 incremental spacing system with clear tiers by hierarchy (e.g. 16/24/32/48) at component, section and page levels (Material Design)
- `adaptive-gutters` - Increase horizontal insets on larger widths and in landscape
- `container-width` - Consistent max content width per device class (e.g. max-w-6xl / 7xl on desktop)
- `z-index-management` - Define layered z-index scale (e.g. 0 / 10 / 20 / 40 / 100 / 1000)
- `fixed-element-offset` - Fixed or sticky bars reserve content insets so scroll content is never hidden behind them
- `scroll-behavior` - Avoid nested scroll regions that interfere with the main scroll experience
- `viewport-units` - Prefer min-h-dvh over 100vh on mobile
- `orientation-support` - Keep layout readable and operable in landscape mode
- `content-priority` - Show core content first on mobile; fold or hide secondary content
- `visual-hierarchy` - Establish hierarchy via size, spacing, contrast — not color alone
- `compact-label-overflow` - Choose badge, status tag, filter chip, or removable value from its semantics; keep essential labels available and disclose unavoidable truncation to pointer and keyboard users
- `chip-collection-reflow` - Wrap the collection before shrinking labels; make a `+n` overflow summary an operable disclosure instead of hiding values

### 6. Typography & Color (MEDIUM)

- `line-height` - Use 1.5-1.75 for body text
- `font-pairing` - Match heading/body font personalities
- `font-scale` - Consistent type scale (e.g. 12 14 16 18 24 32)
- `text-styles-system` - Use the platform type system: Apple Dynamic Type text styles / Material 3 type roles (display, headline, title, body, label) (HIG, MD)
- `weight-hierarchy` - Use font-weight to reinforce hierarchy: Bold headings (600–700), Regular body (400), Medium labels (500) (MD)
- `color-semantic` - Define semantic color tokens (primary, secondary, error, surface, on-surface) mapped per theme; no raw hex in components or per-screen overrides (Material color system)
- `color-dark-mode` - Dark mode uses desaturated / lighter tonal variants, not inverted colors; test contrast separately (HIG, MD)
- `theme-surface-separation` - Cards and surfaces stay clearly separated from the background in each theme; avoid overly transparent surfaces
- `theme-divider-visibility` - Borders and dividers remain visible in every supported theme
- `theme-state-parity` - Pressed/focused/disabled states are equally distinguishable in light and dark themes
- `scrim-legibility` - Measure the composed result and use a scrim strong enough to isolate modal or drawer content; don't reuse one opacity unchecked
- `truncation-strategy` - Prefer wrapping over truncation; when truncating use ellipsis and provide full text via tooltip/expand (Apple HIG)
- `letter-spacing` - Respect default letter-spacing per platform; avoid tight tracking on body text (HIG, MD)
- `number-tabular` - Use tabular/monospaced figures for data columns, prices, and timers to prevent layout shift
- `whitespace-balance` - Use whitespace intentionally to group related items and separate sections; avoid visual clutter (Apple HIG)
- `heading-line-balance` - Use balanced wrapping on short headings as a progressive, user-agent-controlled heuristic; keep natural wrapping readable and never force final words together with blanket nonbreaking spaces
- `long-token-wrapping` - Let URLs, IDs, and user content reflow with `overflow-wrap: anywhere` and a shrinkable flex/grid text child; do not apply `word-break: break-all` to normal prose

### 7. Animation (MEDIUM)

- `duration-timing` - Use shared duration/easing tokens chosen by distance, complexity, platform, and user context so all motion shares one rhythm; test that feedback stays responsive instead of treating one duration as universal
- `transform-performance` - Animate transform/opacity only; never animate width/height/top/left or cause layout reflow
- `loading-states` - Match feedback to the expected wait: nothing for near-instant work, skeletons or shimmer for content loads over ~1s, progress for long operations; no unexplained long waits (Apple HIG)
- `excessive-motion` - Animate 1-2 key elements per view max
- `easing` - Use deceleration when arriving, acceleration when leaving, and linear motion only for constant-rate progress or rotation
- `spring-physics` - Use spring curves where the platform favors them (iOS, gesture-driven motion); otherwise follow `easing` (Apple HIG fluid animations)
- `motion-meaning` - Every animation must express a cause-effect relationship, not just be decorative (Apple HIG)
- `state-transition` - State changes (hover / active / expanded / collapsed / modal) should transition smoothly, not snap
- `continuity` - Screen transitions maintain spatial continuity through shared element / hero transitions or directional slides (MD, HIG)
- `parallax-subtle` - Use parallax sparingly and avoid disorientation (Apple HIG)
- `exit-faster-than-enter` - Exit animations shorter than enter (~60–70% of enter duration) to feel responsive (MD motion)
- `stagger-sequence` - Stagger list/grid item entrance by 30–50ms per item; avoid all-at-once or too-slow reveals (MD)
- `interruptible` - Animations never block input; a tap or gesture cancels in-progress motion immediately (Apple HIG)
- `fade-crossfade` - Use crossfade for content replacement within the same container (MD)
- `scale-feedback` - Subtle scale (0.95–1.05) on press for tappable cards/buttons; restore on release (HIG, MD)
- `gesture-feedback` - Drag, swipe, and pinch must provide real-time visual response tracking the finger (MD Motion)
- `opacity-threshold` - Fading elements should not linger below opacity 0.2; either fade fully or remain visible
- `modal-motion` - Modals/sheets should animate from their trigger source (scale+fade or slide-in) for spatial context (HIG, MD)
- `navigation-direction` - Direction expresses hierarchy: forward/deeper enters from right or below, back exits right or down; keep it consistent (HIG, MD)
- `cancellable-state-transitions` - Rapid state changes must cancel/replace prior micro-interactions safely, set the new final state explicitly, and never depend on an animation-end event for correctness

### 8. Forms & Feedback (MEDIUM)

- `input-labels` - Visible label per input, programmatically associated (`<label for>` or native equivalent); placeholder is not a label
- `error-placement` - Show a specific error below the related field and connect it with aria-describedby
- `error-recovery` - Error messages state the cause and how to fix it, with a recovery path (retry, edit, help link); not just "Invalid input" (HIG, MD)
- `submit-feedback` - Disable the trigger during async submit, show loading, then success or error
- `required-indicators` - Mark required fields (e.g. asterisk)
- `empty-states` - Helpful message and action when no content
- `toast-dismiss` - Auto-dismiss only informational toasts (about 4–6s, paused on hover or focus); toasts with an action such as Undo stay until dismissed or give enough time per `timing-adjustable`
- `confirmation-dialogs` - Confirm before destructive actions
- `input-helper-text` - Provide persistent helper text below complex inputs, not just placeholder (Material Design)
- `disabled-states` - Disabled elements use semantic disabled attributes, reduced opacity (0.38–0.5), cursor change and no action (MD)
- `progressive-disclosure` - Reveal complex options progressively; don't overwhelm users upfront (Apple HIG)
- `inline-validation` - Validate on blur (not keystroke); show error only after user finishes input (MD)
- `input-type-keyboard` - Use semantic input types (email, tel, number) to trigger the correct mobile keyboard (HIG, MD)
- `password-toggle` - Provide show/hide toggle for password fields (MD)
- `autofill-support` - Use autocomplete / textContentType attributes so the system can autofill (HIG, MD)
- `undo-support` - Allow undo for destructive or bulk actions (e.g. "Undo delete" toast) (Apple HIG)
- `success-feedback` - Confirm completed actions with brief visual feedback (checkmark, toast, color flash) (MD)
- `multi-step-progress` - Multi-step flows show step indicator or progress bar; allow back navigation (MD)
- `form-autosave` - Long forms should auto-save drafts to prevent data loss on accidental dismissal (Apple HIG)
- `sheet-dismiss-confirm` - Confirm before dismissing a sheet/modal with unsaved changes (Apple HIG)
- `field-grouping` - Group related fields logically (fieldset/legend or visual grouping) (MD)
- `read-only-distinction` - Read-only state should be visually and semantically different from disabled (MD)
- `focus-management` - After failed submission with multiple errors, focus the error summary; without a summary, focus the first invalid field
- `error-summary` - Put a focusable summary at the top after failed submit, link each item to its invalid field, and retain inline field errors
- `destructive-emphasis` - Destructive actions use semantic danger color (red) and are visually separated from primary actions (HIG, MD)
- `toast-accessibility` - Toasts must not steal focus; use aria-live="polite" for screen reader announcement (WCAG)
- `aria-live-errors` - Form errors use aria-live region or role="alert" to notify screen readers (WCAG)
- `timeout-feedback` - Request timeout must show clear feedback with retry option (MD)

### 9. Navigation Patterns (HIGH)

- `bottom-nav-limit` - Bottom navigation holds at most 5 top-level destinations, never nested sub-navigation (Material Design)
- `drawer-usage` - Use drawer/sidebar for secondary navigation, not primary actions (Material Design)
- `state-preservation` - Back navigation is predictable and restores previous scroll position, filter state, and input (HIG, MD)
- `back-stack-integrity` - Never silently reset the navigation stack or unexpectedly jump to home (HIG, MD)
- `deep-linking` - Key screens are reachable via deep link / URL for sharing and notifications (Apple HIG, MD)
- `tab-bar-ios` - iOS: use bottom Tab Bar for top-level navigation (Apple HIG)
- `top-app-bar-android` - Android: use Top App Bar with navigation icon for primary structure (Material Design)
- `nav-label-icon` - Navigation items have both icon and text label; icon-only nav harms discoverability (MD)
- `nav-state-active` - Current location must be visually highlighted (color, weight, indicator) in navigation (HIG, MD)
- `avoid-mixed-patterns` - Separate primary nav (tabs/bottom bar) from secondary nav (drawer/settings); don't mix Tab + Sidebar + Bottom Nav at the same level (MD)
- `search-accessible` - Search must be easily reachable (top bar or tab); provide recent/suggested queries (MD)
- `breadcrumb-web` - Web: use breadcrumbs for 3+ level deep hierarchies to aid orientation (MD)
- `tab-badge` - Use badges on nav items sparingly to indicate unread/pending; clear after user visits (HIG, MD)
- `overflow-menu` - When actions exceed available space, use overflow/more menu instead of cramming (MD)
- `adaptive-navigation` - Large screens (≥1024px) prefer sidebar; small screens use bottom/top nav (Material Adaptive)
- `navigation-consistency` - Navigation placement stays the same across pages; don't change it by page type
- `modal-vs-navigation` - Modals must not be used for primary navigation flows; they break the user's path (HIG)
- `focus-on-route-change` - After page transition, move focus to main content region for screen reader users (WCAG)
- `persistent-nav` - Core navigation must remain reachable from deep pages; don't hide it entirely in sub-flows (HIG, MD)
- `destructive-nav-separation` - Dangerous actions (delete account, logout) must be visually and spatially separated from normal nav items (HIG, MD)
- `empty-nav-state` - When a nav destination is unavailable, explain why instead of silently hiding it (MD)

### 10. Charts & Data (LOW)

- `chart-type` - Match chart type to data type (trend → line, comparison → bar, proportion → pie/donut)
- `no-pie-overuse` - Avoid pie/donut for >5 categories; switch to bar chart for clarity
- `pattern-texture` - Use colorblind-safe palettes and supplement color with patterns, textures, shapes or labels; avoid red/green-only pairs (WCAG, MD)
- `contrast-data` - Data lines/bars vs background ≥3:1; data text labels follow `color-contrast` (WCAG)
- `data-table` - Provide a table alternative; charts alone are not screen-reader friendly (WCAG)
- `screen-reader-summary` - Provide a text summary or aria-label describing the chart's key insight (WCAG)
- `legend-or-labels` - Identify series with a legend placed near the chart, or label them directly when the dataset is small
- `legend-interactive` - Where series toggling helps, make legend items operable buttons (MD)
- `tooltip-on-interact` - Tooltips/data labels show exact values on hover (web), tap (mobile) and keyboard focus (HIG, MD, WCAG)
- `focusable-elements` - Interactive chart elements (points, bars, slices) must be keyboard-navigable (WCAG)
- `axis-labels` - Label axes with units and readable scale; ticks not cramped, auto-skip on small screens, avoid truncated or rotated labels on mobile
- `responsive-chart` - Charts must reflow or simplify on small screens (e.g. horizontal bar instead of vertical, fewer ticks)
- `empty-data-state` - Show meaningful empty state when no data exists ("No data yet" + guidance), not a blank chart (MD)
- `loading-chart` - Use skeleton or shimmer placeholder while chart data loads; don't show an empty axis frame
- `error-state-chart` - Data load failure must show error message with retry action, not a broken/empty chart
- `animation-optional` - Chart data is readable immediately; entrance animation is optional and follows `reduced-motion` (HIG)
- `large-dataset` - For 1000+ data points, aggregate or sample; provide drill-down for detail instead of rendering all (MD)
- `number-formatting` - Use locale-aware formatting for numbers, dates, currencies on axes and labels (HIG, MD)
- `sortable-table` - Data tables must support sorting with aria-sort indicating current sort state (WCAG)
- `data-density` - Limit information density per chart to avoid cognitive overload; split into multiple charts if needed
- `trend-emphasis` - Emphasize data trends over decoration; avoid heavy gradients/shadows that obscure the data
- `gridline-subtle` - Grid lines should be low-contrast (e.g. gray-200) so they don't compete with data
- `drill-down-consistency` - Drill-down interactions must maintain a clear back-path and hierarchy breadcrumb
- `time-scale-clarity` - Label time granularity (day/week/month) on time series; consider switching when users compare periods

## Icons

Follow the project's existing icon set first. For new work, `../data/icons.csv` lists curated recommendations, not the full set.

| Platform | Default | Fallback |
| --- | --- | --- |
| Web (React) | Phosphor `@phosphor-icons/react`; pick any better-matching glyph from the full set | Heroicons `@heroicons/react` in a matching style |
| React Native | `phosphor-react-native` | `@expo/vector-icons` or `react-native-vector-icons` in a matching style |
| Native iOS / Android | SF Symbols / Material Symbols | Project vector assets |

| Rule | Standard | Avoid |
| --- | --- | --- |
| **Vector-only assets** | SVG or platform vector icons that scale and support theming | Raster PNG icons that blur |
| **One visual language** | One icon family per product; consistent stroke width (e.g. 1.5px or 2px) and one style (filled or outline) per hierarchy level | Mixing families, stroke weights, or filled and outline at the same level |
| **Sizing tokens** | Icon sizes as tokens (e.g. icon-sm, icon-md = 24pt, icon-lg) | Arbitrary 20 / 24 / 28 mixes |
| **Alignment** | Align to the text baseline with consistent padding | Misaligned icons or uneven spacing |
| **Icon contrast** | Meaningful icons and control boundaries at least 3:1 against adjacent colors | Low-contrast icons carrying meaning or state |
| **Brand logos** | Official assets following their usage guidelines (spacing, color, clear space) | Guessed paths, unofficial recoloring, distorted proportions |

## Pre-Delivery Checklist

Select checks for affected behavior on supported platforms; each line names the rules to verify. Web pointer targets follow `web-target-size`; native apps follow `touch-target-size`.

### Visual Quality
- [ ] Icons: `no-emoji-icons`, [Icons](#icons) rules
- [ ] States and tokens: `state-clarity`, `press-feedback`, `color-semantic`, `elevation-consistent`

### Interaction
- [ ] Targets and gestures: `touch-target-size` or `web-target-size`, `touch-spacing`, `gesture-conflicts`, `system-gestures`
- [ ] Feedback: `press-feedback`, `submit-feedback`, `disabled-states`, `duration-timing`, `interruptible`

### Themes
- [ ] Each supported theme checked independently on the actual background: `color-contrast`, `theme-surface-separation`, `theme-divider-visibility`, `theme-state-parity`, `scrim-legibility`

### Layout
- [ ] Affected sizes and orientations, including a narrow layout such as 375px when relevant: `breakpoint-consistency`, `orientation-support`, `adaptive-gutters`
- [ ] Fixed UI: `safe-area-awareness`, `fixed-element-offset`
- [ ] Rhythm and measure: `spacing-scale`, `line-length-control`

### Accessibility
- [ ] Semantics: `icon-context`, `alt-text`, `input-labels`, `system-controls`, `voiceover-sr`
- [ ] Not color alone: `color-not-only`
- [ ] Scaling and motion: `dynamic-type`, `reduced-motion`, `auto-rotation-controls`
- [ ] Keyboard and focus: `focus-not-obscured`, `dragging-alternative`, `focus-management`, `error-summary`
- [ ] Timing and authentication: `timing-adjustable`, `accessible-authentication`
