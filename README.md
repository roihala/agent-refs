# agent-refs

Real examples for coding agents to copy from: code files, whole codebases, UI screens, mobile screens and titles. An agent reads the matching shelf **before** it works, so its first attempt looks like good work instead of generic AI output.

**Guide:** https://app.paradev.com/page/agent-refs-99zbd0

Each entry is the real thing: a vendored source file, a screenshot or a verbatim title. It comes with a source link and a *Look at* line naming what to copy. Every shelf opens with an **Avoid** list of common AI giveaways, each with its fix.

| Shelf | What's in it |
|---|---|
| [`library/code/index.md`](library/code/index.md) | 14 real files (route handler, DB layer, job worker, form, config, errors, CLI, tests, migration…) vendored in `files/` with their licence and a pinned permalink |
| [`library/code/projects.md`](library/code/projects.md) | 20 codebases practitioners recommend for architecture (Redis, SQLite, Postgres, Go stdlib, VS Code, Django, SQLAlchemy, esbuild, TigerBeetle…), each with who recommends it and which files to open |
| [`library/ui/index.md`](library/ui/index.md) | 20 desktop and mobile screens (Linear, Vercel, Stripe Docs, Attio, Resend…) |
| [`library/mobile/index.md`](library/mobile/index.md) | 15 app screens grouped by focal-point principle: hierarchy, isolation, figure and ground, reading path, Hick's law, Fitts's law |
| [`library/titles/index.md`](library/titles/index.md) | 115 real titles, verbatim, grouped by job: reports, essays, headlines, section headings, changelogs and PRs, chart titles |

`articles.md` in each shelf holds the essays that explain *why* the examples work. Examples come first.

## Use it from an agent

**Claude Code** (as a skill):
```bash
git clone https://github.com/roihala/agent-refs ~/agent-refs
ln -s ~/agent-refs ~/.claude/skills/refs
```
Claude then loads [`SKILL.md`](SKILL.md) before code, UI or naming work.

**Any other agent:** add one line to its instructions:
> Before writing code, designing a screen or naming something, read the matching `library/<shelf>/index.md` from https://github.com/roihala/agent-refs, open the 2–3 closest examples (the file itself, not just its note), say which move you're borrowing, and check your output against the shelf's Avoid list before you finish.

Raw files work too, with no clone needed: `https://raw.githubusercontent.com/roihala/agent-refs/main/library/code/index.md`

## How it grows

The library is curated. Agents propose new examples as candidates, and nothing enters `library/` until a human approves it. This repo is an export of the private source, with private and client code removed.

Screenshots and excerpts are kept as references for study. Each one links to its source, and rights stay with the owners.
