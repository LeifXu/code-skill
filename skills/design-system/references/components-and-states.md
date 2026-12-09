# Component Specifications, States & Variants

Preserve existing project component APIs and conventions first. Use the specifications below when defining new reusable components or auditing token/state coverage.

## Interactive States & Accessibility

State precedence (highest to lowest): **`disabled` > `loading` > `active` > `focus` > `hover` > `default`**.

| State | Visual & CSS Contract | Accessibility Contract |
|-------|-----------------------|------------------------|
| **Hover / Active** | Subtle color/surface step (`150ms ease-in-out`); transitions name explicit properties (`color, background-color, border-color, box-shadow`), avoiding `transition: all` | Pointer cursor on interactive controls |
| **Focus** | `:focus-visible` ring: `2px` width + `2px` background offset (`--ring-color`); use `:focus-within` on composite input wrappers | Visible keyboard focus with **≥ 3:1** contrast |
| **Disabled** | `opacity: 0.5`, `pointer-events: none`, `cursor: not-allowed`, muted surface/text | Native `disabled` on form controls; `aria-disabled="true"` on custom elements |
| **Loading** | `pointer-events: none`, content opacity `0.7`; spinner replaces icon/centers in Button, trails in Input, overlays Card/Page | `aria-busy="true"` + `aria-describedby` pointing to `sr-only` status text |
| **Error** | Error border + error focus ring (`--color-error`), message positioned below input and cleared on valid input | `aria-invalid="true"`, `aria-describedby` linked to `role="alert"` message + icon (never rely on color alone) |

**Contrast minimums (WCAG AA)**: normal text **4.5:1**, large text (at least 18pt regular or 14pt bold, equivalent to 24 or about 18.67 CSS px respectively) **3:1**, interactive UI boundaries and focus indicators **3:1**.

**CSS variant pattern**: Set default component variables on the base class (`.btn { background: var(--btn-bg); }`) and override only variables on modifiers (`.btn-secondary`, `.btn-sm`, `.btn-lg`).

## Core Component Contracts

| Component | Variants | Sizes & Geometry | Key Anatomy & Rules |
|-----------|----------|------------------|---------------------|
| **Button** | `default` (primary), `secondary`, `outline`, `ghost`, `link`, `destructive` | `sm`: 32px h, 12×6 pad, 14px text, 16px icon<br>`default`: 40px h, 16×8 pad, 14px text, 18px icon<br>`lg`: 48px h, 24×12 pad, 16px text, 20px icon<br>`icon`: 40×40px, 18px icon | Optional leading/trailing icon + label |
| **Input** | `default`, `textarea`, `select`, `checkbox`, `radio`, `switch` | `sm`: 32px h (`8px 12px` pad, 14px)<br>`default`: 40px h (`8px 12px` pad, 14px)<br>`lg`: 48px h (`12px 16px` pad, 16px) | Optional label above → `[leading icon] value [trailing action]` → helper or error text below |
| **Card** | `default` (sm shadow + 1px border), `elevated` (lg shadow), `outline` (1px border), `interactive` (`sm→md` shadow) | Header `24px 24px 0`, content `24px`, footer `0 24px 24px`, internal gap `16px` | Header (title + description) / Content / Footer (actions) |
| **Badge** | `default`, `secondary`, `outline`, `destructive`, `success`, `warning` | `sm`: 20px h (`4×8` pad, 11px)<br>`default`: 24px h (`4×10` pad, 12px)<br>`lg`: 28px h (`6×12` pad, 14px) | Pill or small radius; warning uses dark text on yellow for contrast |
| **Alert** | `default` (info), `destructive`, `success`, `warning` | `16px` padding, `lg` radius, 1px semantic border + subtle tinted surface | Leading status icon + title + description + optional dismiss `[×]` |
| **Dialog** | Modal with `rgb(0 0 0 / 0.5)` backdrop | Max-width: `sm` 384px, `default` 512px, `lg` 640px, `xl` 768px, mobile `calc(100% - 32px)` | Header + `[×]` / scrollable Content / right-aligned Footer (`[Cancel] [Confirm]`) |
| **Table** | Row states: `default`, `hover` (muted), `selected` (`primary/10%`), `striped` | Cell/header pad `12px 16px`; row height `40px` compact, `48px` default, `56px` comfortable | Align **Left** for text, **Right** for numbers (`tabular-nums`) and actions, **Center** for badges/status |
