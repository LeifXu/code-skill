# Direction and passes

The direction, the nine redesign passes, the boundaries and the final checklist. A full redesign reads all of it in order; a local polish reads only the passes it touches. Every number lives in [tokens](tokens.md); this file holds the rules.

## Direction

For a redesign, derive the visual direction from the product and its audience. Use these prompts where they clarify a decision.

- **Product.** What it does and for whom, in one plain sentence.
- **Character.** Two or three concrete words, like `calm, exact, a little warm` or `fast, technical, playful`. Words like clean, modern, sleek, minimal and premium are not allowed, because they describe every template.
- **World.** The place or material the product naturally belongs to. A note app lives near paper and ink, a monitoring tool near instruments and night shifts, a travel app near maps and window light. This world sets the tint of the neutrals, the accent and the visual.
- **Moments.** One or two places where the screen gets rich color, material and detail, chosen from what the product shows. A rendered card or device inside the preview, a chart whose colors each mean a series, an object from the world placed next to the content. Write what they are.
- **Signature.** One small detail only this product would have, used consistently. A live status dot for a monitoring tool, keycaps for a developer tool, hand drawn underlines for a teaching app, a route line for a delivery app. One detail, not five.

The examples only show the shape of an answer; derive yours from the product in front of you. A real brand (a logo, color or typeface that is not slop) anchors the direction, per the precedence rules in the skill.

## 1. Spacing

- Everything sits on a 4px grid. Margins, paddings, gaps and fixed heights are multiples of 4, so 28 or 104 are fine even though they are not in the scale. A 2px step is fine for nudges inside small controls, and an odd value that exactly centers something stays. One-off values like `mt-[13px]` become scale steps.
- Same thing, same size. All rows in a list share one height and one gap, all cards in a row share one padding.
- Space shows grouping. Space inside a group is smaller than space between groups, so a list reads as one block and sections read as separate ones.
- Things line up. Icons sit in one column, labels start on one line, numbers align right in one column. Nothing is nudged off the line with a stray translate or odd margin.
- Padding follows density: compact panels tighter than cards, cards tighter than page edges.
- Navigation is the densest part of an app, and a section label sits closer to its own items than to the section above it. Measure the sidebar after the pass, it is where spacing breaks most often.

## 2. Color

- Build from one neutral ramp tinted toward the world. Background, raised surfaces, borders and text all come from it.
- In apps and dashboards the surfaces, borders and text stay neutral. People look at them for hours and the content has to carry the color. A screen whose background reads as orange, brown, blue or green has gone too far; the world shows in the accent, the charts and the moments. Landing pages can tint their surfaces further.
- Three text roles, primary, secondary and muted. Not ten slightly different lavenders.
- In the chrome, one accent, used rarely: the primary action, the selection or the one number that matters. A real brand color becomes the accent and leaves the surfaces; otherwise take the accent from the world.
- The moments are the exception. Inside them color can be rich, several hues in a chart, a rendered object with real materials, an image with its own light, as long as it stays inside the world and each color means something.
- Semantic colors only carry meaning, like green for a good change and red for an error, toned down to sit inside the palette.
- Remove hue gradients on surfaces, gradient text, colored glows and shadows, radial washes and blobs, and neon borders. A gradient is allowed only as a small tone shift inside one neutral, like an active row going from #2b2b2b to #1f1f1f.
- Borders are quiet hairlines. On dark themes depth comes from surface steps and hairlines, not shadows; a window or object floating over an image may keep a soft neutral shadow. On light themes shadows are neutral, soft and small.

## 3. Icons

- Every emoji used as an icon or as label decoration becomes a line icon from one set: the project's set, otherwise lucide.
- One size and one stroke everywhere. Icons take the color of their text role and never get their own colors.
- The icon box has the same width in every row and the gap to the label is fixed, so labels align.
- Drop icons that add nothing, like an emoji in every card title. Categories that need color get a small status dot.

## 4. Copy

- Headlines say what the product does for whom, in plain words, so they could not fit another product. Use the facts already on the page.
- No exclamation marks in interface text.
- No greeting headlines like `Welcome back, Damir! 👋`. The title names the context, like the page name or the period, for example `October 2026`.
- Short labels. `Search`, not `Search anything...`.
- A change says what it compares to, like `+12% vs last month` or `3 fewer vs last month`.
- Headlines, subheads, labels, buttons and captions end without a period. Only paragraphs of several sentences keep their periods.
- No hype words like supercharge, seamless, unlock, magic, revolutionize or game-changing, and no `AI-powered` on everything.
- Claims that cannot be checked, like `Loved by 10,000+ teams` or `10x faster`, become quiet and specific if the user confirms they are real, and are removed otherwise. Ask, and list them in the report.
- Mock data looks real, with plausible numbers and names, never `[X]` or `123,456`.
- Badges like `PRO`, `New ✨` or `Beta 🚀` go away unless the product really needs them, and then they are quiet text.

## 5. Type

- Choose type for the character from the token families. Keep a font that is part of a real brand; a default like Inter that nobody chose may be swapped. One interface family plus at most one partner, a mono for figures and meta or a display face for large headlines.
- A few sizes from the scale and two weights, 400 and 500, with 600 at most for rare emphasis. Hierarchy comes from size and color, not weight.
- Sentence case everywhere. `NAVIGATION` or `PAID THIS MONTH` with wide tracking become `Navigation` and `Paid this month`.
- Small text never gets negative letter spacing; readability means bigger, a bit bolder or slightly looser. Tight tracking is only for large display text.
- Numbers use `tabular-nums` and one format across the screen. If one figure is `$48,210`, the next is not `$124,860.40`.
- No italic for emphasis.

## 6. Layout

- Keep the sections and their order. Inside a section, alignment and proportions may change when that makes the screen clearer.
- Apps and dashboards keep real app proportions: the shell fills the viewport with a sidebar and fluid content, and the page is as long as its content. Never shrink an app into a narrow centered column. If the original was drawn as a small window on a backdrop, keep it visibly a window, with desktop proportions inside.
- The strongest landing hero is a scene: one image fills the hero edge to edge, its subject on one side, the headline on the calm part of the same image, the product view rising from the bottom edge. The text block sits in the upper part, between the navigation and the product view, a little above the optical middle. See [visuals](visuals.md) for making the scene.
- Without a scene, use an asymmetric split (text on one side, the visual at least half the width) or text over a large product view below it. Stacked and centered is the template default, kept only for a short hero with no visual.
- In a split, center the text vertically against the visual; if the visual is much taller, shorten it instead of pushing the text down. Prefer one solid visual over floating cards and devices. The nav-to-headline spacing token applies to stacked heroes only.
- Long headlines align left. Centered text works for one or two short lines.
- One primary action and at most one secondary action. Anything else moves out of the hero.
- Navigation stays quiet: logo, the existing links, one button, Log in as a quiet text link. A floating pill header is not required. On small screens the links collapse into one menu button.
- Compose the first screen as a whole. The hero fills the viewport height without a dead empty band; if the content is shorter, center it or let the product view run past the bottom edge so the page invites a scroll.
- On small screens everything stacks in reading order, the headline drops to its mobile size and the visual comes after the actions. A dense preview gets simpler, with fewer rows and columns, instead of being zoomed down; no text in it goes below 11px.

## 7. Details

- Radius follows element size with nested radius math. Not everything is a pill.
- Counts and meta become quiet text, often mono and muted, instead of glowing pills. Keyboard shortcuts become small keycaps.
- Charts sit on a muted grid with muted mono labels. No rainbow bars inside one series, no glowing bars, no uppercase day labels. Placeholder noise is replaced with data that tells something real.
- Charts have a hierarchy. One main chart is clearly the biggest thing on the screen, drawn with care, like smooth lines or a mirrored comparison. Other data blocks are smaller and different in kind, like a ranked list with thin bars or a short table, never a second chart of the same size.
- One accent per chart, on the thing that matters; everything else in neutral steps of the ramp. Several hues only when series must be told apart, and even then one leads.
- Pick the chart type for the data. A trend is a line, a comparison is bars, a share is one stacked bar or a list with bars, a single goal is a progress bar.
- Stat cards are a label, a big figure and a change with its comparison. No sparklines, tallies, mini bars or filler icons. A card can hold a real looking object when it is the very thing its number counts, like bank cards next to spend.
- Vary the sizes. Equal cards side by side with the same content read as a template. Give the grid a rhythm, like compact stats above one wide chart, or a wide chart next to a narrow list.
- The active state is a small surface step with a hairline highlight, not a gradient with a glow.
- Hover and focus states exist and stay inside the palette, with a visible focus ring for keyboard users.
- The signature detail appears where it belongs and nowhere else.

## 8. Visuals

- Decorative filler goes: glossy blobs, orbs, nebulas, floating cubes, glowing grids, holographic brains and robots say nothing about the product.
- A landing hero gets a visual that shows something true. Dashboards and app screens almost never need generated images; their moments come from the product itself, and a physical thing the product deals with, like a payment card, is usually better built in code.
- The product view carries a moment, not just a plain card.
- Before this pass, look at [refs](refs.md) and read [visuals](visuals.md): when a screen needs a visual, how to pick it, prompt it, generate it, place it, and what to do without an image tool.

## 9. Motion

- Remove motion that loops for no reason (`animate-pulse` or `animate-ping` on things that are not live, shimmer on headings, breathing glows, floating elements, parallax), `transition-all`, bouncy springs, `hover:scale` on cards and anything that moves more than a few pixels on hover.
- Keep motion that explains something. A hover is a quick color or surface change, a press is a tiny scale down, a menu fades and rises a few pixels from where it opens, a changed number tweens.
- Transition only color, background, border, opacity and transform, and name them, like `transition-colors` or `transition-[transform,opacity]`. Never animate width, height, top, left, margins or large blurs; they stutter on weak devices.
- One easing curve and a few durations across the screen.
- At most one entrance on load, a short fade and rise for the main content with a small stagger.

## Do not

- Do not rename the product, even when the name has AI in it. Keep a real logo as it is. When the logo itself is slop, like an emoji, a sparkle tile or a gradient wordmark, redraw it flat: the product name in the main family, optionally with a simple glyph from the product's idea in one solid color. Never a glossy or gradient ball, a glow or a gradient tile.
- Do not change what the product is. Keep its features, content and section order unless the user asks for more. Placeholder content that means nothing may be replaced with content that does.
- Do not invent features, claims or data. Showing what the copy already claims is not inventing.
- Do not replace removed decoration with new decoration, or swap one trend for another like glass, grain, noise, neon or bento grids.
- Do not fall back to the same look for every product. The direction decides the palette tint, type and visual, not habit.

## Checklist

Apply relevant items within the requested scope and agreed direction. Brand and project requirements override aesthetic defaults. This is not a list of mandatory findings.

- [ ] Changes follow the chosen direction
- [ ] Spacing on the 4px scale, equal things equal, icons, labels and numbers in aligned columns
- [ ] One tinted neutral ramp, three text roles, one accent with enough contrast
- [ ] No hue gradients, gradient text, glows, colored shadows or color blobs
- [ ] No emoji left; one icon set at one size and stroke
- [ ] Type chosen for the character, weights 400 to 600, no tracked uppercase labels, no italic, no negative tracking on small text
- [ ] No exclamation marks, no trailing periods on short strings, no greeting headline, no unverified claims
- [ ] Numbers in one format with tabular figures
- [ ] Nested radii add up; buttons share the control radius
- [ ] Table row states read apart: header, value in use, selection and keyboard focus
- [ ] A hero has a real visual or a product preview with at least one moment, never filler or a labeled placeholder
- [ ] The first screen is composed as a whole with no dead empty band
- [ ] No looping or bouncy motion, one easing curve, no animated layout properties
- [ ] Right to left screens pass the rules in [rtl.md](rtl.md)
- [ ] None of the "Template look" signs in [signs.md](signs.md) remain: if another product's name fit the screen, push the copy, visual and signature harder

---

Part of unslop by Damir Sokolovsky ([@heydamir](https://x.com/heydamir)), CC BY 4.0. Keep this credit in copies and adaptations.
