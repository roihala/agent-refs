# Titles & short copy — reference library
> Read before naming anything: a report, page, section, slide, PR, product line.

## Avoid (the AI tells)
- **Label instead of claim** ("Performance Analysis", "Q3 Results", "Key Findings") → state the finding as a sentence: "Checkout got 40% slower after the cache change".
- **Empty-verb openers**: Unlocking / Unleashing / Navigating / Empowering / Harnessing / Demystifying X → say what actually happens to X: "Cut Postgres query time in half" instead of "Unlocking Database Performance".
- **"X: A Deep Dive / A Comprehensive Overview / The Ultimate Guide / Everything You Need to Know"** → drop the format announcement; the reader can see it's long. Keep only X, or the claim about X.
- **Colon + abstract subtitle** ("Momentum: Rethinking How Teams Ship") → one line, no colon. If you need two halves, the second must carry a fact, not a mood.
- **Title Case On Every Word** → sentence case. Capitalise the first word and proper nouns only.
- **Rule of three** ("Fast, Simple, and Secure", "Plan. Build. Ship.") → pick the one that is true and specific, and prove it with a number.
- **Hype adjectives**: seamless, robust, powerful, cutting-edge, game-changing, next-generation, revolutionary, elevate, supercharge, transform → delete; replace with the measurable fact the adjective was standing in for.
- **AI vocabulary**: delve, tapestry, landscape, realm, journey, pivotal, crucial, testament, intricate, vibrant, showcase, foster, enhance, underscore → plain words: look at, field, change, key, shows, help, improve.
- **"Beyond X" / "From X to Y" / "X and Beyond"** → false range-making. Name the actual endpoint: "Ship a PR in 10 minutes", not "From Idea to Impact".
- **"It's not X, it's Y" / "Not just X, but Y"** → state Y. Nobody claimed X.
- **"The X? A Y." / "Here's the thing" / "Why X matters"** → false suspense. Give the answer in the title.
- **Invented concept labels** ("The Supervision Paradox", "The Acceleration Trap") → describe the mechanism in ordinary words: "Reviewers approve more when they review less".
- **Hedged non-claims** ("Exploring Potential Approaches to Improving Onboarding") → commit: "Onboarding drops 30% at the email step; remove it".
- **Grandiose stakes** ("will redefine the future of work", "a new era of X") → scale the claim to the evidence you actually have.
- **"X and Y" headings everywhere** ("Challenges and Opportunities", "Awards and Recognition", "Overview and Context") → one noun if it's a label, a sentence if it's a point.
- **"Introducing / Announcing / Welcome to"** → name the thing and what it does: "Stacked pull requests", "Automation dry runs".
- **Em-dash pivot in a title** ("Speed — Without Compromise") → cut the dash and the half after it, or turn it into a plain clause.
- **Intellectually blank counts** ("5 Key Takeaways from the Interviews") → state takeaway #1 as the title; the count says nothing.
- **Generic hero line that fits any company** ("Build the future, faster") → swap-test: if a competitor could paste it on their site unchanged, rewrite with your specific noun and verb.
- **Trailing period on short headings, emoji, exclamation marks** → drop them unless the house style (e.g. Apple, Stripe) deliberately uses the period.

## The test
1. **Swap test:** could this title sit on someone else's report/site unchanged? If yes, it's a label. Add the specific noun, number, or verb.
2. **Disagree test:** could a reader disagree with it? A title nobody can dispute says nothing (strategyu.co).
3. **Skim test:** read only the titles of the doc/deck in order. Do they tell the whole argument?
4. **Scan the Avoid list:** any opener verb, colon-subtitle, triplet, hype adjective, or Title Case? Fix it.
5. **Length:** headline/slide/hero ≤ ~10 words; PR/commit subject ≤ 50–72 chars; page title ≤ 65 chars.

## References

### Barbara Minto / McKinsey action titles — https://strategyu.co/action-titles/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** "Use statements not captions." Every slide or section title is one full sentence with the claim the body proves; reject titles nobody could dispute.
- **Examples:** "Q3 revenue grew 6%, but all of it came from price increases", "Two-thirds of customers who left cited slow delivery, not price", "Approve the two-market pilot by March to launch before summer"
- **Steal for:** report section headings, slide titles, executive summaries.

### Paul Graham essays — https://paulgraham.com/articles.html
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** 2–5 plain words, no colon, no adjectives; often "How to <verb>" or a short noun phrase that names the idea itself. Confident, not clever.
- **Examples:** "How to Do Great Work", "Write Simply", "Founder Mode"
- **Steal for:** essays, docs, internal memos, concept pages.

### Dan Luu — https://danluu.com/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** title IS the thesis, stated bluntly as a full sentence, or a real question the post answers. Sentence case, opinionated, no marketing.
- **Examples:** "There's no reason for software to be slow anymore", "Steve Ballmer was an underrated CEO", "Why is it so hard to buy things that work well?"
- **Steal for:** analysis reports, postmortems, technical write-ups with a finding.

### The Economist (headlines + style guide) — https://cdn.static-economist.com/sites/default/files/pdfs/style_guide_12.pdf
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** subject + strong verb + opinion, in one short declarative sentence. Wit where it fits, never a bad pun; sharpness over familiarity.
- **Examples:** "Britain overtaxes well-paid workers", "Alternatives to GPS are around the corner", "The Swiss watch industry is shrinking but getting swankier" (via economistpuns.com)
- **Steal for:** report titles, newsletter subjects, opinionated recommendations.

### David Ogilvy, Confessions of an Advertising Man — https://en.wikipedia.org/wiki/Confessions_of_an_Advertising_Man
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** the headline carries the news and the promise; a long, concrete, specific headline beats a short vague one. "Five times as many people read the headline as the body copy."
- **Examples:** "At sixty miles an hour, the loudest noise in the new Rolls-Royce comes from the electric clock"
- **Steal for:** landing-page heroes, product announcements, any title that must sell.

### Axios Smart Brevity — https://www.mickmel.com/notes-from-smart-brevity-from-jim-vandehei-mike-allen-and-roy-schwartz/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** ≤6 strong words; short words beat long ones; concrete words you can picture ("crush", "chop") beat abstractions ("process"). Headline, then one-sentence lede with the news.
- **Examples:** (rule-level source) "six or fewer strong words"; "short words are strong words"
- **Steal for:** email subjects, status updates, Slack posts, dashboard card titles.

### GOV.UK content design: clear titles — https://guidance.publishing.service.gov.uk/writing-to-gov-uk-standards/writing-guidelines/clear-titles/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** ≤65 characters, front-load the words people search for, describe the task the reader is doing. Imperative verb for action pages, "-ing" for guidance.
- **Examples:** "How to dispose of hazardous waste in your area" (not "Hazardous waste – new process"), "Submit your business expenses", "Submitting your business expenses"
- **Steal for:** docs pages, help articles, navigation, settings labels.

### Chris Beams, How to Write a Git Commit Message — https://cbea.ms/git-commit/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** imperative mood, ≤50 chars, no trailing period; must complete "If applied, this commit will ___".
- **Examples:** "Refactor subsystem X for readability", "Remove deprecated methods", "Release version 1.0.0"
- **Steal for:** PR titles, commit subjects, changelog lines, task names.

### Linear changelog & Method — https://linear.app/changelog
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** feature name as a plain noun phrase, sentence case, no "Introducing", no adjectives. Principle titles are short imperatives (linear.app/method).
- **Examples:** "Stacked pull requests", "Automation dry runs", "Write issues not user stories"
- **Steal for:** changelogs, release notes, feature headings, principles lists.

### 37signals (Basecamp / Jason Fried) — https://37signals.com/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** 2–4 word blunt opinions, often contrarian, sentence case. A position, not a value word.
- **Examples:** "Planning is guessing", "Companies aren't families", "Err on the side of do"
- **Steal for:** principles, manifesto bullets, section headings in opinion docs, culture pages.

### Apple product pages — https://www.apple.com/iphone/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** 2–4 words with a period; the product name does the work, the line adds one twist (wordplay, a parallel pair) and stops.
- **Examples:** "Pro further.", "Feature stacked. Value packed.", "Love it. Lease it. Upgrade it."
- **Steal for:** hero lines, product cards, short taglines. Caution: the triplet only works with a brand that has earned it; default to one line.

### Stripe Press book titles — https://stripe.press/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** short, evocative main title + a concrete, literal subtitle that says exactly what's inside. The subtitle carries facts (scope, numbers, dates), never a mood.
- **Examples:** "High Growth Handbook — Scaling Startups from 10 to 10,000 People", "Working in Public — The Making and Maintenance of Open Source Software", "An Elegant Puzzle — Systems of Engineering Management"
- **Steal for:** long reports, book-length docs, project names that need a subtitle.
