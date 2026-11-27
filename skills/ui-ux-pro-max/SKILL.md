---
name: ui-ux-pro-max
description: Design, implement, review, or fix pages, components and interactions across web, mobile and desktop, including visual design and accessibility. Use design-system for shared design tokens, themes and component system governance.
---
# UI/UX design and implementation

Start with the product, its audience, the affected screen and the project's existing components. Preserve established brand, content and interaction conventions when making local changes. For a visual redesign aimed at removing an AI-template look, `unslop` can lead the visual direction. Use `design-system` for changes to shared tokens, themes or reusable component specifications.

## Choose the relevant guidance

Prioritize accessible operation and clear feedback. Match layout and motion to the content, platform and input method. An obvious local correction can use the existing component and its preview directly.

The [UI guidelines by topic](references/ui-guidelines.md) cover:

| When working on | Look up these sections |
| --- | --- |
| Input, feedback or assistive technology | Accessibility, Touch & Interaction, Forms & Feedback, Navigation Patterns |
| Visual hierarchy or layout | Style Selection, Layout & Responsive, Typography & Color |
| Rendering, movement or visualization | Performance, Animation, Charts & Data |
| Native app details or a broader review | Common Rules for Professional UI (app), Pre-Delivery Checklist |

Read the relevant headings for the supported platform. A full UI review may use all applicable sections. For a local change, follow its impact into related states, such as keyboard focus in a restyled menu or contrast on a new button background.

## Search the local knowledge base

Use the bundled Python 3 CLI when a question remains. It runs offline with the standard library. On Windows use the available Python 3 launcher. If Python is unavailable, use the topic reference and disclose any lookup the task required. Keep the environment unchanged.

```bash
python3 ~/.agents/skills/ui-ux-pro-max/scripts/search.py "focus not obscured" --domain ux
python3 ~/.agents/skills/ui-ux-pro-max/scripts/search.py "chip badge overflow nowrap" --stack html-tailwind
python3 ~/.agents/skills/ui-ux-pro-max/scripts/search.py "internal analytics dashboard" --design-system
```

Choose the mode that answers the question:

- **Focused design question.** Use one explicit domain. Available domains include `ux`, `icons`, `style`, `product`, `landing`, `typography`, `google-fonts`, `color`, `chart`, `gsap`, `react` (React performance) and `web` (native/app interface guidance). Limit results with `-n` when useful.
- **Stack-specific implementation.** Infer the stack from the project or request, then use `--stack` for that stack. The CLI's `--help` lists supported stacks. For accessibility and text-layout bugs, search the observable outcome first, such as `error summary validation`, `decorative icon aria hidden` or `badge chip label wraps`. Add a stack query for the implementation question.
- **Product or page visual direction.** Use `--design-system` when a coherent pattern, palette, type and effects are needed. Output is ASCII by default or Markdown with `-f markdown`. Optional 1–10 dials adjust `--variance` (minimal to asymmetric), `--motion` (subtle to complex, with a matching GSAP example) and `--density` (spacious to dense spacing tokens).

Use a short query with one intent and a meaningful constraint. Check the category, top result and platform fit. If empty or off-topic, retry once with a narrower query or explicit domain or stack. If it still misses, disclose the gap and distinguish general guidance from a verified match. Keep private project data out of queries and saved output.

### Saving a requested design direction

When persistent project guidance is in scope, save a verified result with `--design-system --persist -p "Project Name" --output-dir "<project-root>"`. Add `--page "dashboard"` for a page override. Read `design-system/<project-slug>/MASTER.md` and apply the relevant `pages/<page>.md` over it. Existing files are skipped by default. Read them and obtain explicit authorization before using `--force` to replace them.

## Validate the change

Inspect affected views and states on the existing development page using screenshots, DOM or computed styles as appropriate. Exercise changed interactions and relevant accessibility behavior on supported devices, themes and viewports. The [delivery checks](references/ui-guidelines.md#pre-delivery-checklist) cover targeted checks and broader reviews.

Choose builds or type checks when required by the project, the user or the affected pipeline. If a preview or interaction could not be verified, state the gap. Report confirmed issues separately from optional design choices.
