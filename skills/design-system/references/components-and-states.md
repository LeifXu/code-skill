# Component Specifications & States

Maps accessibility and state requirements onto tokens and CSS for new reusable components or coverage audits.

## State Styling

Precedence, highest first: `disabled` > `loading` > `active` > `focus` > `hover` > `default`.

| State | CSS contract | Semantics |
|-------|--------------|-----------|
| Hover / active | One surface step via `-hover` / `-active` tokens; transition named properties (`color, background-color, border-color, box-shadow`) over `--duration-fast`, never `transition: all` | Pointer cursor |
| Focus | `:focus-visible` ring `--ring-width` + `--ring-offset` in `--color-ring`; `:focus-within` on composite input wrappers | — |
| Disabled | `opacity: var(--opacity-disabled)`, `pointer-events: none`, `cursor: not-allowed` | Native `disabled`; `aria-disabled="true"` on custom elements |
| Loading | `pointer-events: none`, content opacity `0.7`; spinner replaces the Button icon, trails in Input, overlays Card/page | `aria-busy="true"` + screen-reader status text |
| Error | `--color-error` border and ring; message below the field, cleared once valid | `aria-invalid="true"` + `aria-describedby` to the message; icon alongside color |

**Variant pattern**: the base class reads component variables (`.btn { background: var(--btn-bg); }`); modifiers (`.btn-secondary`, `.btn-sm`) only reassign variables.

## Core Components

| Component | Variants | Sizes & geometry | Anatomy & rules |
|-----------|----------|------------------|-----------------|
| Button | `default`, `secondary`, `outline`, `ghost`, `link`, `destructive` | `sm` 32px h, 12×6 pad, 14px text, 16px icon · `default` 40px, 16×8, 14px, 18px · `lg` 48px, 24×12, 16px, 20px · `icon` 40×40, 18px | Optional leading/trailing icon + label |
| Input | `default`, `textarea`, `select`, `checkbox`, `radio`, `switch` | `sm` 32px h, 12×8 pad, 14px · `default` 40px, 12×8, 14px · `lg` 48px, 16×12, 16px | Label above → `[icon] value [action]` → helper or error below |
| Card | `default` (sm shadow + border), `elevated` (lg shadow), `outline` (border), `interactive` (sm→md shadow) | Header `24px 24px 0`, content `24px`, footer `0 24px 24px`, gap `16px` | Header (title + description) / content / footer actions |
| Badge | `default`, `secondary`, `outline`, `error`, `success`, `warning` | `sm` 20px h, 8×4 pad, 11px · `default` 24px, 10×4, 12px · `lg` 28px, 12×6, 14px | Pill or small radius; warning uses dark text on yellow |
| Alert | `default` (info), `error`, `success`, `warning` | `16px` padding, `lg` radius, semantic border + tinted surface | Status icon + title + description + optional dismiss |
| Dialog | Modal, backdrop `rgb(0 0 0 / 0.5)` | Max width `sm` 384, `default` 512, `lg` 640, `xl` 768px; mobile `calc(100% - 32px)` | Header + close / scrollable content / right-aligned footer `[Cancel] [Confirm]` |
| Table | Rows `default`, `hover` (muted), `selected` (primary/10%), `striped` | Cells `12px 16px`; rows 40 compact / 48 default / 56px comfortable | Text left; numbers (`tabular-nums`) and actions right; status badges centered |

Padding is written horizontal×vertical.
