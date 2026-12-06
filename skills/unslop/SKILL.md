---
name: unslop
description: Polish or redesign an existing interface when the user wants a more intentional visual treatment or wants to remove an AI-template look. Use the requested scope to guide a local refinement or a full visual redesign.
license: CC-BY-4.0
metadata:
  author: Damir Sokolovsky
  x: https://x.com/heydamir
  site: https://heydamir.design/unslop
  upstream: https://github.com/heydamir/unslop (forked from main@620163eedb3529d9cd23a3994ed8d287d06f760d, maintained locally)
---

# Unslop

unslop was created by Damir Sokolovsky ([@heydamir](https://x.com/heydamir)), who started the Unslopping series on X. It is licensed under CC BY 4.0, so keep this credit in any copy or adaptation.

Unslopping fixes the craft and keeps the product: features, content and section order stay, while every size, color, word and image becomes deliberate. Clean but generic is the next template, so a full redesign should also express this product's character. Keep the chrome quiet and put the richness into one or two content moments. Work like a designer doing a redline pass within the requested scope.

## What good looks like

- **One bright element.** Each screen has one polished thing that carries the color and the craft, a rendered object, a painted scene or a rich chart. Everything around it is quiet.
- **Quiet chrome.** Navigation, buttons and text use the tinted neutrals and one accent. Nothing glows or competes with the bright element.
- **A clear idea.** You can say in one sentence what the visual shows and why it belongs to this product.
- **Text on calm space.** The headline sits on space left empty for it, short and specific, with one primary and one secondary action.
- **Real product, real material.** Previews look like the real app with plausible data, and objects have weight, light and shadow.

## Scope and precedence

Use the requested visual outcome to set the scope. Gradients, badges and cards are clues to examine in context. A routine color or spacing correction can follow the existing UI conventions directly.
User requirements, established brand identity and project conventions take precedence over the aesthetic defaults in the references, including font weights, icon dimensions and gradient restrictions. Those defaults are choices for an unslop direction, not universal defects. Preserve intentional brand treatments unless redesigning them is in scope.
If no actionable problem is found, say so; do not manufacture refinement suggestions to fill the report.

## Validation

Prefer the existing development page and hot reload. Validate affected appearance with screenshots, DOM or computed styles and check relevant interactions when behavior changed.
Do not run compilation, a production build, type checks or a full test suite as routine visual validation. Use them only for a relevant pipeline/type/runtime concern, explicit request or applicable project requirement. A successful build does not prove the screen looks correct.
Use as many preview checks as necessary to resolve the actual change, avoiding repeated unchanged renders. If rendering is unavailable, state the visual validation gap rather than substituting build success. Do not install dependencies or restart services solely for an assumed workflow.

## Local polish

Inspect the affected element in its surrounding layout. Read only the matching sections of [passes](references/passes.md) and [tokens](references/tokens.md), preserve unrelated copy, layout, imagery and motion, and verify the changed states. If the request is for feedback, report what the screen shows. A local refinement needs no page-wide audit or direction proposal.

## Full visual redesign

Start with the rendered screen and the files that produce it. Use [visual signs](references/signs.md) to identify patterns worth changing and locate them on the screen. In an RTL interface, apply the [RTL guidance](references/rtl.md) wherever direction or script affects a pass. When the existing design already works, limit changes to the issues the inspection supports.

When implementing from a live page without source and `node` with Playwright is available, save a working copy with `node <skill folder>/scripts/snapshot.mjs <url> unslop/original.html` (also accepts local HTML, `--dark` or `--light`) and compare the rendered copy with `original.live.png`, especially script-drawn backgrounds; if unavailable, work from the provided files or screenshots directly without installing runtime tools. For a screenshot-only implementation, match the original screen in static HTML first. Identify the delivered code as a reconstruction.

Read [passes](references/passes.md) in full: set the direction, then run the nine passes in order (spacing, color, icons, copy, type, layout, details, visuals, motion), respect its "Do not" list and finish with its checklist. Confirm a direction only when a consequential choice remains open and the user has not delegated it. Start any needed image generation once the direction is settled. The passes may be planned together and implemented in one edit. Compare the result with the original findings and report the changes that matter, including any image prompt used.

Exact pass values are in [tokens](references/tokens.md). Visual styles that work or fail are in [visuals](references/visuals.md), finished examples in [refs](references/refs.md), and code treatments like drawing an image in glyphs in [effects](references/effects.md). When a video showing the redesign is requested, use the [story video protocol](references/story-video.md) from the start so the intermediate changes can be captured.
