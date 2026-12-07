# Code — reference library
> Read before designing, writing or reviewing non-trivial code. Imitate the moves.

## Avoid (the AI tells)
- **Abstraction for single-use code** (interface + factory + base class for one caller) → write the concrete thing inline; extract only on the 3rd real repetition, and only when the callers truly share a concept.
- **Wrapper class around one function** (`FooManager` with one method) → a plain function. A class must hide state or a hard decision, or it shouldn't exist.
- **"Manager / Helper / Util / Service" names** → name the thing by what it *is* or *does* (`Invoice`, `parse_header`). If you can't name it, the boundary is wrong.
- **`try/except` that swallows or logs-and-continues** → let it raise. Catch only where you can actually recover or must translate; assert invariants and crash loudly on programmer errors.
- **Defensive checks for impossible states** (`if x is None` after a guaranteed assignment) → parse once at the boundary into a type that can't be invalid; trust it inside.
- **Config / flags / params nobody asked for** → hardcode the one value in use. Add the knob when the second real value appears.
- **Comments narrating the code** (`# increment i`) → delete. Comment the *why*, the invariant, the surprising constraint — or replace it with an assert.
- **God-file / 300-line function** → split by concept, keep control flow (the ifs/switches) in the parent and push pure leaf work into helpers; ~70 lines per function is a good ceiling.
- **Shallow layers that pass arguments straight through** → collapse them. Prefer few deep modules (small interface, lots of work behind it) over many thin ones.
- **Reinventing the stdlib / an existing project helper** → grep the codebase and the language's standard library first; reuse what's there.
- **Naming and style that ignore the surrounding file** → match the local conventions (casing, error style, file layout) even where you'd choose differently.
- **Tests that assert mock call sequences** → test behaviour against real objects or a fake; mock only slow/non-deterministic boundaries (network, clock, payment).
- **Premature DRY merging two lookalike blocks** → tolerate duplication until the shape is clear; when a shared helper grows flags per caller, inline it back.
- **Speculative generality "for the future"** → solve the problem you know you have now; delete code paths with no caller.
- **Rewriting working code from scratch** → refactor in small, behaviour-preserving steps; old code holds bug fixes you can't see.

## References

### John Ousterhout — A Philosophy of Software Design — https://web.stanford.edu/~ouster/cgi-bin/aposd.php
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Make modules *deep*: a small, simple interface hiding a large, complex implementation. Judge a class by interface cost vs. functionality delivered.
- **Move:** Kill pass-through methods and pass-through variables; if a layer adds no abstraction, merge it with its neighbour.
- **Move:** "Define errors out of existence" — design the API so the error case can't happen (e.g. delete-if-exists semantics) instead of adding handlers.
- **Move:** Pull complexity downward: the module absorbs the hard case so every caller doesn't have to.
- **Steal for:** designing a new module/API; reviewing a PR that adds layers or classes.

### Sandi Metz — The Wrong Abstraction — https://sandimetz.com/blog/2016/1/20/the-wrong-abstraction
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** "Duplication is far cheaper than the wrong abstraction." When a shared helper has sprouted parameters and conditionals per caller, inline it back into each caller, delete the unused branches, then re-extract only what's truly common.
- **Move:** Don't let sunk cost protect an abstraction — its existence is not evidence it's right.
- **Steal for:** refactoring a helper with boolean/mode flags; deciding whether to DRY two similar blocks.

### Dan Abramov — Goodbye, Clean Code — https://overreacted.io/goodbye-clean-code/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Before deduplicating, ask what the change costs: abstractions couple code that will later need to diverge. Repetitive-but-independent beats clever-but-entangled.
- **Move:** Don't "clean up" a teammate's code unilaterally; refactors are a team trade-off, not a hygiene reflex.
- **Steal for:** resisting the urge to refactor adjacent code while doing a task; review etiquette.

### Casey Muratori — Semantic Compression — https://caseymuratori.com/blog_0015
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Write the concrete code first, straight-line. Only when you see the *same thing written twice* do you compress it into a function — reuse is discovered, not designed up front.
- **Move:** "Make your code usable before you try to make it reusable." No class hierarchy before there's working code to compress.
- **Steal for:** greenfield features; any temptation to start by drawing classes/interfaces.

### Alex Kladov (matklad) — Push Ifs Up And Fors Down — https://matklad.github.io/2023/11/15/push-ifs-up-and-fors-down.html
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Move conditionals to the caller: functions take already-decided, non-optional inputs (`fn f(x: T)` not `fn f(x: Option<T>)`). Branching concentrated in one place is easier to read and reason about.
- **Move:** Push loops down into batch functions (`process(items)` not `for i in items: process(i)`) — enables batching, amortised setup and performance wins.
- **Steal for:** restructuring nested-if spaghetti; designing hot-path APIs.

### Alex Kladov (matklad) — ARCHITECTURE.md — https://matklad.github.io/2021/02/06/ARCHITECTURE.md.html
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Keep a short codemap: "where is the thing that does X" plus the architectural invariants — especially *absences* ("the model layer never imports the UI").
- **Move:** Name important files/modules/types but don't link them (links rot); keep it short so it stays true.
- **Steal for:** onboarding to a repo before editing; deciding where new code belongs instead of creating a new god-file.

### TigerBeetle — TIGER_STYLE.md — https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Assert arguments, return values, pre/postconditions and invariants (aim ~2 per function). Assertion failure = crash; it's the only correct response to corrupt state. Split compound asserts.
- **Move:** Distinguish *operating errors* (expected: handle them all) from *programmer errors* (assert, never catch).
- **Move:** Hard limit ~70 lines per function; when splitting, keep control flow (if/switch) in the parent, move non-branching logic to helpers.
- **Move:** Put a limit on everything (loops, queues, retries); declare variables at the smallest scope; comments explain *why*.
- **Steal for:** error-handling decisions; reviewing long functions; reliability-critical code.

### Alexis King — Parse, Don't Validate — https://lexi-lambda.github.io/blog/2019/11/05/parse-don-t-validate/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** At the system boundary, convert loose input into a precise type (`NonEmpty`, a validated `Config` dataclass) instead of returning `bool` and re-checking later.
- **Move:** Once parsed, the core never re-validates — no scattered `if not x` defensive checks; illegal states are unrepresentable.
- **Steal for:** request handlers, CLI/config loading, anything ingesting JSON/user input.

### Google Engineering Practices — What to look for in a code review — https://google.github.io/eng-practices/review/reviewer/looking-for.html
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Flag over-engineering: "solve the problem you know needs to be solved now, not the one you speculate might need solving in the future."
- **Move:** Check every line: is it more complex than needed? Could a reader understand it quickly? Comments explain *why*, not *what*.
- **Move:** Consistency with the existing codebase wins over personal preference unless the style guide says otherwise.
- **Steal for:** self-reviewing a diff before declaring done; reviewing others' PRs.

### Google Testing Blog — Don't Overuse Mocks — https://testing.googleblog.com/2013/05/testing-on-toilet-dont-overuse-mocks.html
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Prefer real objects, then fakes; mock only when the real dependency is slow, non-deterministic or unavailable.
- **Move:** A test that is mostly `when(...).thenReturn(...)` asserts your implementation, not behaviour — it breaks on refactor and passes on bugs. Rewrite it against real collaborators.
- **Steal for:** writing or reviewing tests; any test file heavier on mock setup than assertions.

### The Grug Brained Developer — https://grugbrain.dev/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** Complexity is the enemy; the best weapon is "no" — say no to features/abstractions, and when forced, the 80/20 solution.
- **Move:** Wait for good "cut points" to emerge before factoring; early abstractions are usually wrong.
- **Move:** Name intermediate expressions (`is_active = ...; if is_active and ...`) instead of clever one-liners — easier to read and to debug.
- **Move:** Respect Chesterton's fence: understand why existing code is there before removing it.
- **Steal for:** a gut-check on any design that feels clever; deciding scope.

### Go Proverbs (Rob Pike) — https://go-proverbs.github.io/
`approved 2026-12-07` · added 2026-12-06 · used 0
- **Move:** "A little copying is better than a little dependency." Copy 10 lines instead of importing a package or creating a shared util.
- **Move:** "The bigger the interface, the weaker the abstraction." Define tiny interfaces at the consumer, not big ones at the producer.
- **Move:** "Errors are values" and "Don't just check errors, handle them gracefully" — wrap with context and return; never silently drop.
- **Move:** "Clear is better than clever."
- **Steal for:** dependency decisions, interface design, error-propagation style in any language.

