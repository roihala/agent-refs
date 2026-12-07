# Titles — examples
> Real titles, verbatim. Before naming anything, find the closest group and match its shape.

Every line in groups 1–6 was copied from a page loaded on 2026-12-06 (curl / GitHub API). Nothing is
paraphrased. Typography (curly quotes, em dashes, casing) is kept as the source had it. Only the
**Rewrites** section is invented, and it is marked as such.

## Avoid (the AI tells)
- **Gerund openers: "Unlocking / Empowering / Harnessing / Leveraging"** → say what happened: "Rebuilding Linear's delta sync read path"
- **"A Comprehensive Guide to X" / "Everything You Need to Know"** → name the task: "Accept a payment", "Set up your endpoint"
- **"Navigating the X landscape"** → name the actual thing and the actual claim
- **"The Future of X" / "Beyond X" / "X 2.0"** → state the change: "Arc is shutting down"
- **"Why X Matters"** → give the claim itself: "Culture matters", "Individuals matter"
- **Hype verbs: supercharge, revolutionize, transform, elevate, seamless** → a plain verb plus a number or object: "Speeding up C++ build times"
- **Triplet lists: "Faster, Smarter, Better"** → one concrete benefit: "Email for developers"
- **Colon + abstract noun tail ("Project X: Insights and Learnings")** → put the finding in the title: "Almost all the growth in global coal use since the late 1980s has come from China"
- **Title Case On Every Word for a sentence-length title** → sentence case, as Linear, Stripe, Cloudflare, OWID all do
- **"Key Takeaways" / "Overview" / "Introduction" as section heads** → a heading that answers a question: "How you're paid", "Root cause analysis", "What you'll get"
- **Incident titles with feelings ("A Difficult Day", "Learning from Our Mistakes")** → service + event + date: "Cloudflare outage on November 18, 2025"
- **Chart titles that describe the axes ("CO2 Emissions Over Time")** → the finding as a sentence: "Global CO2 emissions from fossil fuels are set to fall in 2026"
- **PR titles like "Improvements and fixes" / "Update code"** → scope prefix + exact change: "net/netip: preserve the zero Addr in Next"
- **Emoji and exclamation marks in report titles** → none; the one exception is a brand with a known voice (HEY)
- **Hedged non-claims ("Exploring the potential of…")** → commit: "There's no reason for software to be slow anymore"

## titles-1 · Reports & postmortems
`approved 2026-12-07` · collected 2026-12-06
- "Cloudflare outage on November 18, 2025" — Cloudflare blog https://blog.cloudflare.com/tag/post-mortem/
- "Cloudflare outage on February 20, 2026" — Cloudflare blog https://blog.cloudflare.com/tag/post-mortem/
- "Route leak incident on January 22, 2026" — Cloudflare blog https://blog.cloudflare.com/tag/post-mortem/
- "Cloudflare service outage June 12, 2025" — Cloudflare blog https://blog.cloudflare.com/tag/post-mortem/
- "What came first: the CNAME or the A record?" — Cloudflare blog https://blog.cloudflare.com/tag/post-mortem/
- "A deep dive into Cloudflare’s September 12, 2025 dashboard and API outage" — Cloudflare blog https://blog.cloudflare.com/tag/post-mortem/
- "The impact of the Salesloft Drift breach on Cloudflare and our customers" — Cloudflare blog https://blog.cloudflare.com/tag/post-mortem/
- "Major data center power failure (again): Cloudflare Code Orange tested" — Cloudflare blog https://blog.cloudflare.com/tag/post-mortem/
- "Code Orange: Fail Small is complete. The result is a stronger Cloudflare network" — Cloudflare blog https://blog.cloudflare.com/tag/post-mortem/
- "Postmortem of database outage of January 31" — GitLab https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/
- "Jepsen: NATS 2.12.1" — Jepsen https://jepsen.io/analyses/nats-2.12.1
- "Jepsen: Amazon RDS for PostgreSQL 17.4" — Jepsen https://jepsen.io/analyses/amazon-rds-for-postgresql-17.4
- "A decade of major cache incidents at Twitter" — Dan Luu https://danluu.com/
- "Notes on Cruise's pedestrian accident" — Dan Luu https://danluu.com/
- "Major errors on this blog (and their corrections)" — Dan Luu https://danluu.com/
- "Postmortem Culture: Learning from Failure" — Google SRE book https://sre.google/sre-book/postmortem-culture/
- "How Stripe uses graph search and state machines to auto-remediate a global database fleet" — Stripe https://stripe.com/blog/engineering
- "Rebuilding Linear’s delta sync read path" — Linear https://linear.app/now
- "AI coding has made CI a bottleneck, so we reworked ours to keep up" — Linear https://linear.app/now
- "Supporting faster file load times with memory optimizations in Rust" — Figma https://www.figma.com/blog/engineering/
- **Pattern:** the system + what happened + when; no adjectives about how bad it was. Analyses lead with the cause ("X made Y a bottleneck, so we…") or the method ("graph search and state machines").

## titles-2 · Essays & blog posts
`approved 2026-12-07` · collected 2026-12-06
- "How to Do Great Work" — Paul Graham https://paulgraham.com/articles.html
- "Founder Mode" — Paul Graham https://paulgraham.com/articles.html
- "Default Alive or Default Dead?" — Paul Graham https://paulgraham.com/articles.html
- "Write Like You Talk" — Paul Graham https://paulgraham.com/articles.html
- "The Bus Ticket Theory of Genius" — Paul Graham https://paulgraham.com/articles.html
- "Superlinear Returns" — Paul Graham https://paulgraham.com/articles.html
- "Things that used to be hard and are now easy" — Julia Evans https://jvns.ca/
- "Firecracker: start a VM in less than a second" — Julia Evans https://jvns.ca/
- "Reasons I still love the fish shell" — Julia Evans https://jvns.ca/
- "Code-driven AI illustrations are more useful than images from dedicated image models" — Simon Willison https://simonwillison.net/
- "We’re going to need default hard budget caps on pretty much everything" — Simon Willison https://simonwillison.net/
- "Hide your slop PR descriptions behind `<details><summary>`" — Simon Willison https://simonwillison.net/
- "What Working At Stripe Has Been Like" — Patrick McKenzie https://www.kalzumeus.com/archive/
- "How Discount Brokerages Make Money" — Patrick McKenzie https://www.kalzumeus.com/archive/
- "Marketing Software, For People Who Would Rather Be Building It" — Patrick McKenzie https://www.kalzumeus.com/archive/
- "There's no reason for software to be slow anymore" — Dan Luu https://danluu.com/
- "In defense of simple architectures" — Dan Luu https://danluu.com/
- "Why is it so hard to buy things that work well?" — Dan Luu https://danluu.com/
- "Commoditize Your Complement" — Gwern https://gwern.net/index
- "Banner Ads Considered Harmful" — Gwern https://gwern.net/index
- "If your product is Great, it doesn't need to be Good." — Paul Buchheit https://paulbuchheit.blogspot.com/
- "Do You Trust Apple?" — Stratechery https://stratechery.com/
- "Apps, Agents, and Aggregation" — Stratechery https://stratechery.com/
- **Pattern:** the claim or the question, said the way you'd say it out loud. Either a flat assertion ("X is more useful than Y"), a how-to with a concrete object, or a short coined phrase the essay then defines.

## titles-3 · Website hero + subhead
`approved 2026-12-07` · collected 2026-12-06 · format: "headline" / "subhead"
- "The product development system for teams and agents" / "Purpose-built for planning and building products. Designed for the AI era." — Linear https://linear.app/
- "Financial infrastructure to grow your revenue." / "Accept payments, handle business banking, and implement custom revenue models—from your first transaction to your billionth." — Stripe https://stripe.com/
- "Your shortcut to everything." / "A collection of powerful productivity tools all within an extendable launcher. Fast, ergonomic and reliable." — Raycast https://www.raycast.com/
- "It’s not about saving time." / "It’s about feeling like you’re never wasting it." — Raycast (lower section) https://www.raycast.com/
- "Manage any project, coordinate every team. Master your company with Basecamp." / "The famously straightforward, easiest-to-use project management platform." — Basecamp https://basecamp.com/
- "MacBook Air" / "Might takes flight." / "Now supercharged by M5." — Apple https://www.apple.com/macbook-air/
- "A shared brain for your team and agents." / "Notion turns your team’s knowledge into the context your AI is missing." — Notion https://www.notion.com/
- "A farewell to Arc" / "Arc is shutting down in 16 days" — Arc https://arc.net/
- "Superpowers, everywhere you work" / "Mail, Docs, and AI that works in every app and tab" — Superhuman https://superhuman.com/
- "Where people find the time to meet" / "Making time for millions of people every month." — Cal.com https://cal.com/
- "Email for developers" / "The best way to reach humans instead of spam folders. Deliver transactional and marketing emails at scale." — Resend https://resend.com/
- "Maybe don’t put it on the public internet." / "A Zero Trust identity-based connectivity platform that replaces your legacy VPN…" — Tailscale https://tailscale.com/
- "We finally fixed your email + calendar!" / "Gmail, Outlook, and Apple got complacent and took their eye off the ball. Then along came HEY." — HEY https://www.hey.com/
- "Build in a weekend" / "Scale to millions" — Supabase https://supabase.com/
- "Computers for agents, from sandboxes to production" / "Give your agent its own hardware-isolated Linux computer. Deploy what it builds without changing platforms." — Fly.io https://fly.io/
- "Easy to use and privacy-friendly Google Analytics alternative" / "Plausible is powerful, lightweight analytics. No cookies, just insights." — Plausible https://plausible.io/
- "Your product's context layer" / "PostHog ingests and stores your analytics, errors, replays, and business data so you and your agents can query and act on it." — PostHog https://posthog.com/
- **Pattern:** the headline names the category or the one promise in ≤8 words; the subhead does the explaining with concrete nouns (payments, spam folders, Linux computer). The memorable ones have a voice: a joke (Tailscale), a dare (HEY), a contrast pair (Supabase, Raycast).

## titles-4 · Section headings inside a page
`approved 2026-12-07` · collected 2026-12-06
- "The outage" — Cloudflare postmortem https://blog.cloudflare.com/18-november-2025-outage/
- "How Cloudflare processes requests, and how this went wrong today" — Cloudflare postmortem https://blog.cloudflare.com/18-november-2025-outage/
- "The query behaviour change" — Cloudflare postmortem https://blog.cloudflare.com/18-november-2025-outage/
- "Other impact during the incident" — Cloudflare postmortem https://blog.cloudflare.com/18-november-2025-outage/
- "Remediation and follow-up steps" — Cloudflare postmortem https://blog.cloudflare.com/18-november-2025-outage/
- "Broken recovery procedures" — GitLab postmortem https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/
- "Data loss impact" — GitLab postmortem https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/
- "Root cause analysis" — GitLab postmortem https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/
- "Improving recovery procedures" — GitLab postmortem https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/
- "Set up your endpoint" — Stripe docs https://docs.stripe.com/webhooks
- "Create a handler" — Stripe docs https://docs.stripe.com/webhooks
- "Test your handler" — Stripe docs https://docs.stripe.com/webhooks
- "Don't manipulate the raw body request" — Stripe docs https://docs.stripe.com/webhooks
- "Verify with official libraries (recommended)" — Stripe docs https://docs.stripe.com/webhooks
- "What you'll get" — GOV.UK https://www.gov.uk/universal-credit
- "How you're paid" — GOV.UK https://www.gov.uk/universal-credit
- "How your wages affect your payments" — GOV.UK https://www.gov.uk/universal-credit
- "If you live with your partner" — GOV.UK https://www.gov.uk/universal-credit
- "Report a change of circumstances" — GOV.UK https://www.gov.uk/universal-credit
- **Pattern:** a heading is either an imperative the reader does ("Create a handler"), the question they came with answered as a phrase ("How you're paid", "If you live with your partner"), or a plain label of what the section contains ("Data loss impact"). Never "Overview".

## titles-5 · Changelog, release & PR titles
`approved 2026-12-07` · collected 2026-12-06
- "Stacked pull requests" — Linear changelog https://linear.app/changelog
- "Bring your own key (BYOK)" — Linear changelog https://linear.app/changelog
- "Coding sessions: environments, browser use, and updated pricing" — Linear changelog https://linear.app/changelog
- "Vercel Sandbox now supports Arm®" — Vercel changelog https://vercel.com/changelog
- "Elastic build machines can now select a 14 vCPU machine" — Vercel changelog https://vercel.com/changelog
- "Vercel CDN adds cache bypass rules for frameworks" — Vercel changelog https://vercel.com/changelog
- "SHA-256 Git repositories are now in public preview" — GitHub changelog https://github.blog/changelog/
- "New GitHub Apps and OAuth apps require expiring user tokens" — GitHub changelog https://github.blog/changelog/
- "The GitHub command palette, rebuilt" — GitHub changelog https://github.blog/changelog/
- "Billing usage report API limited to the past 24 months" — GitHub changelog https://github.blog/changelog/
- "net/netip: preserve the zero Addr in Next" — golang/go commit https://github.com/golang/go/commits
- "os: avoid kill(-1) when Signal races with Release" — golang/go commit https://github.com/golang/go/commits
- "testing: document the B/op and allocs/op benchmark columns" — golang/go commit https://github.com/golang/go/commits
- "Do not ICE when instantiating enum with discriminant overflow" — rust-lang/rust #167079 https://github.com/rust-lang/rust/pull/167079
- "Print 'interrupted by signal' before collecting a backtrace" — rust-lang/rust #167107 https://github.com/rust-lang/rust/pull/167107
- "rustdoc: Improve display of tuples in rendered HTML" — rust-lang/rust #167113 https://github.com/rust-lang/rust/pull/167113
- "perf(ui): skip peer avatar and follow updates when cursors move" — tldraw #11793 https://github.com/tldraw/tldraw/pull/11793
- "perf(arrows): keep geometry stable when editing other shapes" — tldraw #11781 https://github.com/tldraw/tldraw/pull/11781
- "fix(examples): tidy info dialog spacing and scroll dividers" — tldraw #11761 https://github.com/tldraw/tldraw/pull/11761
- **Pattern:** product changelogs = "<Thing> now <does X>" or just the feature's name; PRs = `scope: lowercase imperative verb + exact object + condition` ("when cursors move", "in Next"). The condition clause is what makes it real.

## titles-6 · Chart & slide titles that state the finding
`approved 2026-12-07` · collected 2026-12-06
- "Almost all the growth in global coal use since the late 1980s has come from China" — Our World in Data https://ourworldindata.org/atom-data-insights.xml
- "The ozone hole over Antarctica grew rapidly in the 1980s, but stopped growing in the late 1990s" — Our World in Data https://ourworldindata.org/atom-data-insights.xml
- "Electricity demand per person has tripled in Asia this century, but barely changed elsewhere" — Our World in Data https://ourworldindata.org/atom-data-insights.xml
- "Globally, women are now more likely to enroll in higher education than men" — Our World in Data https://ourworldindata.org/atom-data-insights.xml
- "In China, more than one in five workers is still employed in agriculture" — Our World in Data https://ourworldindata.org/atom-data-insights.xml
- "No matter what poverty line you choose, the share of the global population below it has declined" — Our World in Data https://ourworldindata.org/atom-data-insights.xml
- "Egg production kills more animals than beef, pork, and lamb combined" — Our World in Data https://ourworldindata.org/atom.xml
- "No matter how you ask, more Americans are negative than positive about AI" — Our World in Data https://ourworldindata.org/atom.xml
- "Data centres are turning Trump voters into Democrats" / "The backlash could swing close races in the midterms" — The Economist, Graphic detail https://www.economist.com/graphic-detail/2026/10/12/data-centres-are-turning-trump-voters-into-democrats
- "Why Americans have stopped buying new homes" / "Mortgage lock-in is preventing nearly 1m property sales a year" — The Economist https://www.economist.com/graphic-detail/2026/10/19/why-americans-have-stopped-buying-new-homes
- "France is rioting. The rest of Europe is surprisingly peaceful" — The Economist https://www.economist.com/graphic-detail/2026/10/27/france-is-rioting-the-rest-of-europe-is-surprisingly-peaceful
- "In MAGA-land people are dying faster than they are being born" — The Economist https://www.economist.com/graphic-detail/2026/09/22/in-maga-land-people-are-dying-faster-than-they-are-being-born
- "What having a daughter does to a boss" / "Male managers hire more women after becoming a “girl dad”" — The Economist https://www.economist.com/graphic-detail/2026/09/18/what-having-a-daughter-does-to-a-boss
- "The blue wave was powered by moderate Democrats" — The Economist https://www.economist.com/graphic-detail/2026/11/06/the-blue-wave-was-powered-by-moderate-democrats
- "74% of U.S. Latinos Say They’ve Seen or Heard About ICE Activity in Their Local Area" — Pew Research Center https://www.pewresearch.org/short-reads/
- "Two-Thirds of Americans Disapprove of Trump’s Handling of the Russia-Ukraine War" — Pew Research Center https://www.pewresearch.org/short-reads/
- "Younger and LGBTQ Adults in the U.S. Stand Out for Finding Friendship Online" — Pew Research Center https://www.pewresearch.org/short-reads/
- **Pattern:** a full sentence with a verb that a reader could disagree with. Subject + direction of change + the comparison ("but barely changed elsewhere", "more … than …"). Numbers when you have them (74%, two-thirds, 1m).

## Rewrites — AI-ish → real-style
`rewrite` · NOT real titles; modeled on the bank above
1. "Unlocking Performance: A Deep Dive into Our Build Pipeline" → "Cutting CI time from 14 to 6 minutes" (group 1/2 shape: method + result)
2. "Navigating the Incident of March 3rd: Lessons Learned" → "Checkout outage on March 3, 2026" (group 1: service + event + date)
3. "Empowering Teams with Seamless Collaboration" → "Shared drafts for every project" (group 3: category/promise in ≤6 words)
4. "Key Insights from Q3 Analytics" → "Most signups now come from mobile, but most revenue still comes from desktop" (group 6: finding with a contrast)
5. "Overview" (section head) → "What broke and for how long" (group 4: answer-as-phrase)
6. "Enhancements and Bug Fixes" (PR) → "billing: retry failed webhooks once before marking the invoice unpaid" (group 5: scope + verb + condition)
7. "Revolutionizing Video Creation with AI" (hero) → "Videos for your business" / "Send us your photos. Get back a 30-second ad you can post today." (group 3: plain headline, concrete subhead)
8. "Exploring the Potential of Agents in Code Review" → "Agents catch typos, not design mistakes" (group 2: a claim someone could argue with)
9. "Comprehensive Guide to Setting Up Webhooks" → "Set up your endpoint" (group 4: imperative)
10. "New Feature Announcement: Exciting Updates to Search!" → "Search now finds text inside PDFs" (group 5: "<Thing> now <does X>")
