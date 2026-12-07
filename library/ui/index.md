# UI — examples
> Real screens. Look at the shot, copy the move.

## Avoid (the AI tells)
- Centered hero + 3 identical feature cards with emoji icons underneath.
- Purple→blue gradient on the headline text or the primary button.
- Every section in a rounded card with a drop shadow; cards inside cards.
- Three or more accent colors; status pills in a rainbow with no meaning.
- Headline in Title Case that says nothing ("Unlock Your Potential", "Supercharge Your Workflow").
- Hero illustration that is a generic blob/3D abstract instead of the actual product UI.
- Equal visual weight everywhere: same font size for label and value, same gray for everything.
- Pricing with the middle card scaled up, glowing border, and a "Most Popular 🔥" ribbon.
- Dashboard KPI tiles with fake sparkline gradients and no time range control.
- Body text centered across 900px+; line length wider than ~75 characters.
- Default shadcn look untouched: same radius, same zinc, same spacing — no decision visible.
- Empty states that are a big cartoon illustration + "Nothing here yet!" with no next action.

## Examples

### ui-1 · Linear — landing hero + product shell — https://linear.app
`approved 2026-12-07` · captured 2026-12-06
![Linear home hero: left-aligned two-line headline over a dark app screenshot](shots/ui-1-linear-hero.jpg)
![Linear home second viewport: logo row, then one sentence split white/gray](shots/ui-1-linear-hero-2.jpg)
- **Look at:** headline is left-aligned, ~64px, two lines, max ~800px wide; subline is one short gray line, and the *real app* (sidebar + issue view) starts at y≈530 as the hero image. Shot 2: one long sentence where the first clause is white and the rest is muted gray — hierarchy inside a single paragraph; tiny mono uppercase labels ("FIG 0.1", "POWERING THE COMPANIES…").
- **Steal for:** landing hero

### ui-2 · Vercel — landing hero — https://vercel.com
`approved 2026-12-07` · captured 2026-12-06
![Vercel hero: black page, glowing triangle center, headline left, three short lines right](shots/ui-2-vercel-hero.jpg)
![Vercel second viewport: big statement headline, chat UI mock, feature list on right](shots/ui-2-vercel-hero-2.jpg)
- **Look at:** three-column hero on pure black — 2-word headline left (~72px, tight tracking), one luminous mark center, three plain lines of copy right; only white + grays. Primary CTA is white pill, secondary is outlined dark pill. Logo row sits at the fold bottom. Shot 2: a real product UI fragment (chat panel) as the visual, a right column with a gray "Features" label over a plain link list.
- **Steal for:** landing hero

### ui-3 · Resend — landing hero — https://resend.com
`approved 2026-12-07` · captured 2026-12-06
![Resend hero: serif "Email for developers" left, dark 3D cube right](shots/ui-3-resend-hero.jpg)
- **Look at:** a serif display face (~96px) against a sans UI — one typographic contrast does all the branding. Monochrome: black, white, gray; the one secondary action is a text link with a copy icon ("Setup prompt"), not a second button.
- **Steal for:** landing hero

### ui-4 · Cal.com — landing hero — https://cal.com
`approved 2026-12-07` · captured 2026-12-06
![Cal.com hero: huge centered headline with inline image chips and a "Booked" pill embedded in the text](shots/ui-4-cal-hero.jpg)
- **Look at:** product UI fragments embedded *inside* the headline (a photo chip, a clock chip, an "Intro call 30m · Booked" pill) — the headline is the demo. Two equal-width sign-up buttons (Google light, Microsoft dark) instead of "Get started". Nav in a rounded floating bar.
- **Steal for:** landing hero

### ui-5 · Vercel — pricing — https://vercel.com/pricing
`approved 2026-12-07` · captured 2026-12-06
![Vercel pricing: three tiers in one bordered strip, big prices, icon feature lists](shots/ui-5-vercel-pricing.jpg)
- **Look at:** three tiers share one outer border with 1px dividers — no separate floating cards. Price at ~64px, "/mo." small mono. "Popular" is just a small gray chip next to "Pro"; the only highlight is Pro's button being filled white. Every feature line has a thin line-icon.
- **Steal for:** pricing

### ui-6 · Linear — pricing — https://linear.app/pricing
`approved 2026-12-07` · captured 2026-12-06
![Linear pricing: four columns separated by hairlines, small prices, checklists, buttons aligned at bottom](shots/ui-6-linear-pricing.jpg)
- **Look at:** price is *small* (~18px) next to plan name (~24px) — the plan, not the number, leads. Four columns divided by vertical hairlines, no cards. All CTAs aligned on one baseline at the bottom; only one is filled (Business). The one accent is the indigo "Billed yearly" toggle.
- **Steal for:** pricing

### ui-7 · shadcn/ui — dashboard example — https://ui.shadcn.com/examples/dashboard
`approved 2026-12-07` · captured 2026-12-06
![Dark dashboard: sidebar, 4 KPI cards with delta pills, area chart with range toggle](shots/ui-7-shadcn-dashboard.jpg)
- **Look at:** 4 KPI tiles: small gray label, ~28px value, delta as a tiny outlined pill top-right, then a one-line *interpretation* ("Down 20% this period / Acquisition needs attention"). Chart card has a segmented range control (3 months / 30 days / 7 days) top-right. Charts are monochrome grays — no color needed.
- **Steal for:** dashboard

### ui-8 · shadcn/ui — data table — https://ui.shadcn.com/examples/tasks
`approved 2026-12-07` · captured 2026-12-06
![Dark task table: filter input, dashed faceted filter buttons, rows with tag, status icon, priority arrow](shots/ui-8-shadcn-table.jpg)
- **Look at:** toolbar = text filter + dashed-border "+ Status / + Priority" facet buttons left, "View" + one filled "Add Task" right. Rows ~49px, hairline dividers, title truncated with ellipsis; type as an outlined tag inline before the title; status and priority as icon+word (no colored pills). Row actions hidden behind "…".
- **Steal for:** table

### ui-9 · Attio — product table in a marketing hero — https://attio.com
`approved 2026-12-07` · captured 2026-12-06
![Attio CRM table: companies with domain chips, deal chips, colored ICP fit and ARR tags](shots/ui-9-attio-table.jpg)
- **Look at:** light table where color is *semantic only*: ICP Fit (green/purple/orange text tags) and ARR (blue/green/yellow fills); everything else is gray. Domains as small blue outlined chips. Column headers each carry a tiny icon. "AI" badges on AI-filled columns. Floating terminal + chat windows overlap the table edges to show agent context.
- **Steal for:** table

### ui-10 · shadcn/ui — settings / control panel — https://ui.shadcn.com/examples/playground
`approved 2026-12-07` · captured 2026-12-06
![Playground: big textarea left, right rail with mode toggle, model select, three sliders with values](shots/ui-10-shadcn-settings.jpg)
- **Look at:** settings as a ~200px right rail next to the work area, not a separate page. Each control = label left + current value right-aligned on the same line, slider below. Header row: title left, preset select + Save / View code / Share + "…" right.
- **Steal for:** form

### ui-11 · Vercel — new project / empty state — https://vercel.com/new
`approved 2026-12-07` · captured 2026-12-06
![Vercel new project: repo URL input with Deploy, empty bordered box with three Continue-with buttons](shots/ui-11-vercel-empty.jpg)
- **Look at:** empty state with zero illustration: a bordered box holding three equal "Continue with GitHub/GitLab/Bitbucket" buttons + one line of fine print, and a fallback text line under it ("drag and drop… or choose a file or folder"). The fastest path (paste a URL → Deploy) sits above it. Content column ~820px centered.
- **Steal for:** form

### ui-12 · Stripe Docs — docs page — https://docs.stripe.com/payments/accept-a-payment
`approved 2026-12-07` · captured 2026-12-06
![Stripe docs: left nav, article with tabs, right "On this page" TOC](shots/ui-12-stripe-docs.jpg)
- **Look at:** 3-column docs: left nav ~250px with uppercase section headings, content ~800px, right "ON THIS PAGE" TOC with active item in the accent. Variant choice as two layers of tabs (Checkout/Elements/Mobile boxed, then underline tabs). Agent-era affordances under the title: "Ask about this page · Copy for LLM · View as Markdown". "Optional" labels in small gray after TOC items.
- **Steal for:** docs

### ui-13 · Linear — changelog — https://linear.app/changelog
`approved 2026-12-07` · captured 2026-12-06
![Linear changelog: "Now" title, filter tabs, date with orange dot on a left timeline, entry title and screenshot](shots/ui-13-linear-changelog.jpg)
- **Look at:** date in a left column (~300px) on a thin vertical rule with one orange dot — the only color on the page. Entry title ~32px, then a full-width product screenshot, then prose. Category filter as plain text tabs (active = white, rest gray), search pill right.
- **Steal for:** changelog

### ui-14 · Resend — changelog — https://resend.com/changelog
`approved 2026-12-07` · captured 2026-12-06
![Resend changelog: serif title, date on timeline, dark image card, entry title and one-line summary, author avatars](shots/ui-14-resend-changelog.jpg)
- **Look at:** same timeline pattern as Linear but each entry leads with a designed image card (serif title + real UI fragment), then title, a one-sentence summary, and stacked author avatars. Search with ⌘K hint + Subscribe button share one row with the serif page title.
- **Steal for:** changelog

### ui-15 · Stripe — annual letter landing (report) — https://stripe.com/annual-updates/2024
`approved 2026-12-07` · captured 2026-12-06
![Stripe 2024 annual letter: headline and two paragraphs left, a paper-like letter preview right](shots/ui-15-stripe-report.jpg)
- **Look at:** a report presented as an *object*: the letter rendered as a white page with shadow on the right, text-dense, dated. Left: ~56px headline, two short paragraphs (~20px, readable measure ~450px), one CTA. Faint vertical grid lines show the column structure.
- **Steal for:** report

### ui-16 · Paco Coursey — personal one-pager — https://paco.me
`approved 2026-12-07` · captured 2026-12-06
![Paco.me: dark gray page, narrow text column, three small columns Building/Projects/Writing](shots/ui-16-paco-minimal.jpg)
- **Look at:** all ~16px text, no headings bigger than body; hierarchy comes from gray vs white and from small gray column labels (Building / Projects / Writing). Content width ~640px, generous line-height (~28px). One serif italic phrase as the only flourish. Background #1a1a1a, not pure black.
- **Steal for:** report

### ui-17 · PostHog — homepage (counter-style example) — https://posthog.com
`approved 2026-12-07` · captured 2026-12-06
![PostHog: desktop-OS metaphor with icons on both sides, window with hero, orange buttons, joke cookie banner](shots/ui-17-posthog-counter.jpg)
- **Look at:** the opposite of the minimal school: the whole site is a desktop OS (icons down both edges, the page is a "window"), highlighter-marker on key words, chunky orange 3D buttons, a self-mocking cookie banner. Works because it is committed 100% — copy only if going all-in on personality.
- **Steal for:** landing hero

### ui-18 · Linear — mobile hero — https://linear.app (390×844)
`approved 2026-12-07` · captured 2026-12-06
![Linear mobile: 4-line headline, gray subline, app screenshot cropped at right edge](shots/ui-18-linear-mobile.jpg)
- **Look at:** headline stays left-aligned (~38px, 4 lines), 24px side gutter. The desktop app screenshot is *not* shrunk to fit — it's shown at legible scale and bleeds off the right edge. Nav collapses to Log in / Sign up pill / hamburger.
- **Steal for:** mobile

### ui-19 · Vercel — mobile hero — https://vercel.com (390×844)
`approved 2026-12-07` · captured 2026-12-06
![Vercel mobile: glowing triangle top, centered headline, mono subline, two full-width stacked buttons](shots/ui-19-vercel-mobile.jpg)
- **Look at:** desktop's 3-column hero re-stacked: visual on top, headline centered, the three right-column lines collapse to one mono line. Both CTAs become full-width stacked pills (~44px tall), filled above outlined. Logo row becomes a horizontal scroll strip.
- **Steal for:** mobile

### ui-20 · Stripe Docs — mobile docs page — https://docs.stripe.com/payments/accept-a-payment (390×844)
`approved 2026-12-07` · captured 2026-12-06
![Stripe docs mobile: hamburger with page title, breadcrumb, TOC icon button, title, tabs](shots/ui-20-stripe-docs-mobile.jpg)
- **Look at:** both sidebars vanish: left nav → hamburger + truncated page title in the top bar; right TOC → one small icon button beside the breadcrumb. Tabs and callout keep desktop styling; body at ~17px with 24px gutters.
- **Steal for:** mobile
