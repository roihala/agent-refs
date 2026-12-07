---
name: refs
description: "Roi's experimental reference library — great real-world examples per domain (code & architecture first; ui, titles) that agents read BEFORE working, so the first attempt imitates great work instead of generic AI output. Use before writing, designing or reviewing non-trivial code or architecture (also UI, mobile design and naming). Also `/refs add <url> [note]` when Roi points at an example he likes or hates, `/refs review` to walk him through pending candidates, and whenever he reacts to output (\"love it\", \"sounds like AI\", \"ugly\"). Triggers: \"/refs\", \"reference this\", \"learn from this\", \"like this site\", \"add this to my references\"."
---

# refs

Two shelves, beside this file:
- `library/<domain>/` — **holy**. Only what Roi approved. Agents never write here on their own.
- `candidates/<domain>/` — the staging shelf. Anything an agent finds, proposes or infers lands here first — on an **open PR, never merged** until Roi approves its contents (`/push`'s "green means merge" does not apply here).

**The page** — https://app.paradev.com/page/references-4idlyq (id `97031ddc-7950-4b05-aca9-1a1fd8132c07`): one tab per type, approved over waiting. The repo is the source; the page only mirrors it. After any change here: `page/build.py <tmp> && superset pages publish <tmp> --page 97031ddc-7950-4b05-aca9-1a1fd8132c07 -l "<what changed>"`. New domain → add it to `TABS` in `page/build.py`.

One folder per domain: `index.md` (an **Avoid** list + the examples), the example files themselves, and `articles.md`.

**A reference is the real thing, never an article about it**: a screenshot of a real screen, a real title verbatim, a real code file, a real codebase with the files to open. Articles (essays, guides) are second: they live in `<domain>/articles.md` and explain *why* an example works — never instead of one. Each example carries a source link and 1–3 lines of *look at*: what exactly to copy from it.

## Use (before the work)

1. Pick the domain(s). Read `library/` first; `candidates/` only if the library has nothing fitting — and say so.
2. Choose the 2–3 references whose **Steal for** fits the task. Open the example itself — read the file, open the screenshot — not just its note.
3. Before building, state one line: *borrowing <move> from <ref>.*
4. Before shipping, run the domain's **Avoid** list over the output. Fix every hit.

## Grow (everything goes through Roi)

- **Roi points at something** (`/refs add <url> [note]`) → fetch it (screenshot if visual), capture the thing itself (screenshot / verbatim text / file / frames) with a *look at* line concrete enough to imitate ("one accent, only on the primary action" — never "clean, modern"), write it to `candidates/`, and **show him the entry**. It enters `library/` on his yes.
- **Roi reacts to output** ("sounds like AI", "love it") → log it in `log.md` (date · domain · refs used · his words), draft the resulting Avoid line or ref promotion into `candidates/`, surface it.
- **`/refs review`** → walk him through `candidates/` one at a time (keep / edit / drop). Approved → moved into `library/`; dropped → deleted. Surface pending candidates in the end-of-run report whenever any exist.

## Self-edit rule

THIS SKILL SHOULD BE AS MINIMALISTIC AS POSSIBLE. Before writing any change, ask: **how can I do this with as few words as I possibly can?** New instruction? Rewrite the line it belongs in — do not append. Library files grow; this file doesn't.
