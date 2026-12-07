# UI — reference library
> Read before designing any screen, page, or report. Imitate the moves, not the pixels.

## Avoid (the AI tells)
- Purple→blue (or any rainbow) gradient as the hero background or button fill.
- Centered hero + subhead + two buttons + a row of three identical icon/title/blurb cards.
- Emoji as icons, or a different icon in a tinted rounded square heading every card.
- Every card the same size, same padding, same shadow — no element allowed to dominate.
- Glassmorphism on every surface; blur used as decoration instead of only on layers that float over content.
- More than one accent color; accent spent on headings, borders and badges instead of the one primary action.
- Pill tags/badges on everything ("New", "AI", "Pro", status chips nobody needs).
- Title Case Section Headings In Bold 24px when a 13px muted label would do; hierarchy carried by size alone.
- Generic copy: "Unlock the power of…", "Seamless", "Revolutionize your workflow", lorem-style stat tiles.
- Big soft drop shadows (0 10px 30px rgba(0,0,0,.2)) and 24px+ radii on everything.
- Spinners/skeletons that flash for 50ms; hover effects that shift layout (font-weight change, scale on cards).
- Pure #000 backgrounds with pure #fff text and gray-500 borders — no surface elevation steps.

## References

### Linear (product + redesign write-up) — https://linear.app/now/how-we-redesigned-the-linear-ui
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Generate the whole theme from three inputs — base color, accent color, contrast — in LCH, so surfaces (bg → panel → dialog → modal) step up in perceptually even lightness instead of hand-picked grays. One accent only.
- **Move:** Reduce noise by aligning, not adding: labels, icons and buttons in sidebar/tabs/headers sit on shared vertical and horizontal lines; dividers and borders are near-invisible (low-alpha), so alignment does the structuring.
- **Move:** Dense list rows (~32–36px), 13px UI text, muted secondary metadata pushed right; color reserved for status icons, not row backgrounds.
- **Move:** Marketing pages on near-black: one huge tight-tracked headline (negative letter-spacing), short muted subline, then a real product screenshot as the hero — never an illustration.
- **Steal for:** dark dashboards, internal tools, list/table-heavy apps, theming systems.

### Vercel Geist (design system) — https://vercel.com/geist/introduction
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Named type tokens by role, not size alone: `heading-14…72`, `label-12…20`, `copy-13…24`, `button-12/14/16`. Labels (single-line UI) and copy (multi-line, taller line-height) are different tokens even at the same px.
- **Move:** 10-step gray scale with fixed jobs: steps 1–3 component bg (default/hover/active), 4–6 borders (default/hover/active), 7–8 high-contrast bg, 9–10 text (secondary/primary). Use solid grays; alpha grays only where the bg must show through.
- **Move:** Geist Sans for UI + Geist Mono for numbers, IDs, code and kbd hints — mono is a semantic signal, not decoration.
- **Move:** Black/white high-contrast primary button; every other button is a quiet bordered or ghost variant.
- **Steal for:** building a token set from scratch; any dev-tool or dashboard UI; deciding which gray goes where.

### Vercel Web Interface Guidelines — https://vercel.com/design/guidelines
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Hit target ≥24px desktop / 44px mobile even when the visual is smaller; inputs ≥16px on mobile to stop iOS zoom.
- **Move:** Loading: delay showing a spinner ~150–300ms, then keep it visible ≥300–500ms; keep the original button label beside the indicator. "Saving…", "Rename…" use a real ellipsis.
- **Move:** Persist filters, tabs, pagination and open panels in the URL; optimistic updates with rollback or Undo instead of confirm dialogs.
- **Move:** Animate only transform/opacity, list the transitioned properties explicitly (never `transition: all`), honor reduced-motion, anchor motion to where it physically starts.
- **Move:** Every element aligns to something (grid, baseline, edge, optical center); balance icon stroke weight against adjacent text weight.
- **Steal for:** the polish/QA pass on any interactive screen — run it as a checklist before calling UI done.

### Rauno Freiberg — Web Interface Guidelines + site — https://interfaces.rauno.me · https://rauno.me
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** No font weights below 400; medium headings at 500–600; never change weight on hover/selected (layout shift).
- **Move:** List items have no dead zones between them — grow padding instead of margins so the whole row is clickable.
- **Move:** Input icons/prefixes sit absolutely inside the field with padding and focus the input on click; toggles apply instantly, no "Save".
- **Move:** Decorative glows/gradients get `pointer-events: none`; `-webkit-font-smoothing: antialiased` everywhere.
- **Move:** The portfolio itself: a single narrow column, small type, almost no chrome — the craft lives in interaction details, not layout.
- **Steal for:** forms, menus, lists; any time an interaction "feels off" but looks fine.

### Emil Kowalski — https://emilkowal.ski (and https://sonner.emilkowal.ski)
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Default to no animation; animate only frequent-but-not-constant feedback. Keyboard-driven actions (cmd-K, shortcuts) get none.
- **Move:** UI motion ≤ ~200–300ms with ease-out (custom cubic-bezier, not the browser default `ease`); enter from `scale(0.95)+opacity 0`, never from `scale(0)`.
- **Move:** Sonner pattern for toasts: stacked, collapsed to show depth, expand on hover, swipe to dismiss, bottom corner, one line + optional action — no colored full-width banners.
- **Move:** Personal site: one ~640px column, title + muted one-line description per item, no cards, no images in the index.
- **Steal for:** motion decisions, toasts/drawers, writing-centric index pages.

### Paco Coursey — https://paco.me
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Whole site is a short text column: name, a few sentences, then lists of `title — one-line description`. Hierarchy from gray value (primary text vs. muted gray-11), not size or boxes.
- **Move:** Radix-style 12-step color scales (gray1–12 + alpha variants) as the only palette; `strong` just bumps to gray12 at weight 600.
- **Move:** Media sits in 12px-radius frames with a 1px gray ring (inset white-10% ring in dark mode) instead of shadows.
- **Move:** Author of cmdk — the command menu as primary navigation: one input, grouped results with muted 12px group labels, kbd hints right-aligned.
- **Steal for:** personal/portfolio pages, about pages, reports that should read like a letter; command palettes.

### Stripe Docs & Dashboard — https://docs.stripe.com
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Three-pane docs: nav left, prose center (~700px measure), sticky live code sample right that tracks the section you're reading.
- **Move:** Numbers in tabular figures, right-aligned in tables; currency and IDs in mono; status as small text + dot, not filled pills.
- **Move:** Copy is concrete and imperative ("Create a PaymentIntent"); every concept gets a minimal real example before prose explaining it.
- **Move:** Marketing (stripe.com) uses the one big gradient moment *once*, as a canvas behind a hard black headline — everything below is white space and product screenshots. One loud thing, earned.
- **Steal for:** docs, API references, financial tables, onboarding flows.

### Raycast — https://www.raycast.com
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Dark marketing site where the product window is the hero, shown at real size with real content, lit by a single subtle colored glow behind it.
- **Move:** Keyboard-first UI language everywhere: `⌘ K`-style kbd chips in muted mono, action bar at the bottom of the window listing primary action + "Actions ⌘K".
- **Move:** Frosted (vibrancy) material only on the floating launcher window over the desktop — the one place glass is earned because something is behind it.
- **Move:** List rows: 16px icon, title, muted subtitle, accessories right-aligned; selection = one solid highlight row, no borders.
- **Steal for:** command palettes, launcher/quick-action UIs, dark product marketing with liquid-glass done right.

### Things 3 (Cultured Code) — https://culturedcode.com/things/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Huge whitespace and one accent (blue) used for checkboxes and the "new to-do" action only; headings are bold black, metadata tiny and gray.
- **Move:** Lists open in place — a to-do expands into a white card with notes/checklist, pushing siblings down, instead of a modal.
- **Move:** Magic Plus button: one floating primary action that can be dragged to where the item should go.
- **Move:** Areas/projects shown as progress pies (tiny circular fill) instead of numeric badges.
- **Steal for:** personal productivity apps, calm consumer UIs, empty states, mobile list design.

### Apple Human Interface Guidelines — https://developer.apple.com/design/human-interface-guidelines
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Materials (Liquid Glass) belong to the navigation/control layer floating above content — never to the content itself; content scrolls beneath it.
- **Move:** Hierarchy via a fixed text-style ladder (Large Title 34, Title 1 28, Headline 17 semibold, Body 17, Subheadline 15, Footnote 13, Caption 12) — pick from the ladder, don't invent sizes.
- **Move:** Semantic colors (label / secondaryLabel / tertiaryLabel, systemBackground / secondarySystemBackground) so dark mode is a mapping, not a redesign.
- **Move:** 44×44pt minimum touch targets; one prominent (filled) button per view, the rest plain/tinted.
- **Steal for:** any glass/translucent treatment, iOS/macOS-feeling web apps, dark-mode color mapping.

### Refactoring UI — https://www.refactoringui.com
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** De-emphasize instead of emphasize: make secondary text lighter gray and smaller rather than making the primary bolder/bigger.
- **Move:** Labels are a last resort — show "12 in stock" not "Stock: 12"; when needed, labels are small muted uppercase or lowercase captions above a prominent value.
- **Move:** Constrained scales decided up front: spacing (4, 8, 12, 16, 24, 32, 48, 64…), type (12, 14, 16, 18, 20, 24, 30, 36, 48), 8–10 shades per color.
- **Move:** Start with too much whitespace, then remove; fewer borders — separate with spacing, bg tint, or shadow instead.
- **Steal for:** fixing a screen that "looks off" without knowing why; building a first spacing/type scale.

### Dia / Arc (The Browser Company) — https://www.diabrowser.com
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Editorial landing: a single sentence of big serif-ish type, lots of air, product appears in a real window — no feature grid.
- **Move:** Copy in a human, specific voice (what you'd do on a Tuesday) instead of capability lists.
- **Move:** Chrome recedes into a tinted sidebar/frame so the content area is the brightest surface on screen.
- **Steal for:** consumer product landing pages, launch pages, anywhere voice matters more than features.

## Finding more
- **godly.website** — curated, high-taste web design with live video previews; filter by "dark" or "minimal" for landing-page moves.
- **mobbin.com** — real shipped app screens and full flows (web + iOS); the place to see how Linear/Notion/Stripe actually solve onboarding, settings, empty states.
- **curated.design** — tight gallery of product/SaaS sites; good for spotting restraint (type-led heroes, screenshot-as-hero).
- **darkmodedesign.com** — dark-only gallery; use when the brief is "dark, one accent" to avoid reinventing near-black surface stacks.

