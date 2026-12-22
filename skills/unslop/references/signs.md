# Signs of slop

Go through every group and note each sign you find with where it lives. Each group names the pass in [passes.md](passes.md) that holds its fix; values are in [tokens.md](tokens.md).

## Surfaces and color → Color pass

- Purple to blue or violet to pink gradients on backgrounds, cards, buttons or the active nav item
- Gradient text in headings, numbers or the logo
- Colored glows, like `shadow-[0_0_20px_rgba(139,92,246,0.5)]`, `drop-shadow` on emoji or glowing pills
- Radial color washes or blurred blobs behind content
- Neon or high contrast colored borders
- Many near identical tints of one hue for text, like five lavenders
- Every element highlighted, so nothing stands out
- Glass cards with a white inner highlight and a colored shadow

## Type → Type pass

- Headings at weight 800 or 900
- Uppercase labels with wide tracking, like `NAVIGATION` or `PAID THIS MONTH`
- Too many sizes and weights on one screen
- Numbers in mixed formats, like `$48,210` next to `$124,860.40`, or `07`
- Negative letter spacing on small text
- Italic used for emphasis

## Icons → Icons pass

- Emoji as nav icons, label decoration or status, like 🏠 📥 🚀 💰 ⚠️ 📈 🔥 😬, or inside pills and counts, like `18 👤`
- Icons in many sizes and colors, or nudged off the column
- A sparkle ✨ for anything AI

## Spacing → Spacing pass

- Arbitrary values, like `mt-[13px]`, `ml-[7px]`, `h-[31px]`
- Rows in one list with different heights or gaps; uneven padding inside sibling cards
- Groups that sit closer to their neighbours than to their own items
- Big empty gaps above a section and cramped space below it

## Copy → Copy pass

- Greeting headlines, like `Welcome back, Damir! 👋`
- Exclamation marks and `!!`
- Changes without a reference, like `+12%!!` or `3 less!!`
- Wordy placeholders, like `Search anything...`
- Hype words, like supercharge, seamless, unlock, magic, revolutionize
- Trailing periods on labels and buttons
- Fake looking data, like `$123,456` or `[X]`

## Components → Details pass

- Glowing pills for counts, plans, shortcuts or status
- `PRO`, `New ✨`, `Beta 🚀` badges everywhere
- Every element a full pill, from search to buttons to cards
- Charts with rainbow, glowing or pill shaped bars, or uppercase day labels
- Every chart or stack in several shades of the accent, so nothing leads
- Sparklines, tallies or mini bars added to every stat card
- Equal cards side by side, each with the same chart or layout
- Logo as a gradient tile with a sparkle, a gradient wordmark, a glossy orb or a glowing dot (fix under Do not)

## Landing pages and heroes → Layout and Copy passes

- A pill badge above the headline, like `✨ Introducing X 2.0`
- A headline that could fit any product, like `Supercharge your workflow with AI`, or with gradient or shimmer
- Floating blobs, orbs, grids and glowing lines behind the hero
- Everything stacked and centered: headline, text, buttons and a picture below
- Three or more buttons, or chips and avatars stacked under the buttons
- `Trusted by 10,000+ teams`, rows of avatar dots or five stars without a source
- Feature cards with an emoji, a bold title and a vague line each

## Visuals → Visuals pass and visuals.md

- Glossy 3D blobs, orbs, liquid chrome or a purple nebula as the hero visual
- Stock robots, glowing brains, circuit lines or holograms for anything AI
- Text, fake buttons or a fake logo baked into an image
- An image with a hard edge or a different black that does not blend into the page
- A visual on every section

## Motion → Motion pass

- `animate-pulse`, `animate-ping` or breathing glows on things that are not live
- `transition-all` and `hover:scale` on cards and buttons
- Bouncy springs and overshoot on simple UI
- Everything flying in on load from different directions
- Parallax, floating loops and elements that move on scroll
- Animating width, height, top or left

## Right to left → rtl.md

On an RTL screen, every rule in [rtl.md](rtl.md) that the screen breaks is a sign: missing `dir`/`lang`, unmirrored layout or directional icons, physical `ml-*`/`left-*` properties, tracking or fake italic on Arabic, mixed digit systems, unisolated Latin and signed numbers, Latin punctuation, Arabic hype, decorated scripture.

## Template look

Not slop, but what a cleaned up screen falls back to when nobody made a decision. Check for them after the passes.

- Pure grey #161616 page, Inter, white text and the old brand color on one button, on a product whose world is warm or bright → a ramp tinted toward the world and an accent from it
- A headline that would fit another product if you swapped the name → say what this product does, with its own nouns
- A hero visual that is an empty box or a generic picture → a product preview in code or an image from the world
- Every product getting the same layout, type and palette → let the direction choose

---

Part of unslop by Damir Sokolovsky ([@heydamir](https://x.com/heydamir)), CC BY 4.0. Keep this credit in copies and adaptations.
