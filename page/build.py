#!/usr/bin/env -S uv run --quiet --script
# /// script
# dependencies = ["markdown"]
# ///
"""Render refs/library + refs/candidates into one page directory: a tab per domain.

Usage: page/build.py <out_dir>   then   superset pages publish <out_dir> --page <id>
"""
import html, re, shutil, sys
from pathlib import Path

import markdown

ROOT = Path(__file__).resolve().parent.parent
OUT = Path(sys.argv[1])
SHELVES = [("library", "Approved"), ("candidates", "Waiting for your yes")]
# Tab per domain; codebases get their own tab, articles render last inside each domain.
TABS = [("code", "Code", "index.md"), ("codebases", "Codebases", None),
        ("ui", "UI", "index.md"), ("mobile", "Mobile", "index.md"), ("titles", "Titles", "index.md")]


def render(md_file: Path, prefix: str) -> str:
    text = md_file.read_text()
    text = re.sub(r"^# .*\n", "", text, count=1)  # the tab already names the domain
    # make relative asset links point at the copied folder
    text = re.sub(r"(\]\()(?!https?:)([^)]+\))", lambda m: m.group(1) + prefix + m.group(2), text)
    text = re.sub(r"(?m)^([^|\n].*)\n(\|)", r"\1\n\n\2", text)  # tables need a blank line before them
    return markdown.markdown(text, extensions=["tables", "fenced_code"])


def sources(domain: str, shelf: str):
    if domain == "codebases":
        f = ROOT / shelf / "code" / "projects.md"
        return [(f, "code")] if f.exists() else []
    base = ROOT / shelf / domain
    return [(base / n, domain) for n in ("index.md", "articles.md") if (base / n).exists()]


if OUT.exists():
    shutil.rmtree(OUT)
OUT.mkdir(parents=True)

tabs, panels = [], []
for key, label, _ in TABS:
    body, counts = [], {}
    for shelf, shelf_label in SHELVES:
        parts = []
        for f, d in sources(key, shelf):
            src = ROOT / shelf / d
            dest = OUT / shelf / d
            if src.exists() and not dest.exists():
                shutil.copytree(src, dest, ignore=shutil.ignore_patterns("*.md"))
            cls = "articles" if f.name == "articles.md" else ""
            inner = render(f, f"{shelf}/{d}/")
            if cls:
                inner = f"<details><summary>Articles</summary>{inner}</details>"
            parts.append(f'<div class="{cls}">{inner}</div>')
        n = sum(len(re.findall(r"^#{2,3} [a-z]+-\d", f.read_text(), re.M)) for f, _ in sources(key, shelf) if f.name != "articles.md")
        counts[shelf] = n
        empty = '<p class="empty">Nothing here yet.</p>'
        body.append(f'<section class="shelf {shelf}"><h2>{shelf_label} <span>{n}</span></h2>{"".join(parts) or empty}</section>')
    tabs.append(f'<button data-tab="{key}">{label} <span>{counts["library"]}·{counts["candidates"]}</span></button>')
    panels.append(f'<div class="panel" id="{key}">{"".join(body)}</div>')

css = """
:root{--bg:#0b0b0c;--fg:#ececed;--mut:#8a8a8f;--line:#232326;--acc:#7c9cff;--card:#131315}
@media (prefers-color-scheme:light){:root{--bg:#fafafa;--fg:#111;--mut:#666;--line:#e4e4e7;--card:#fff;--acc:#3b5bdb}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--fg);font:15px/1.6 -apple-system,Inter,system-ui,sans-serif}
header{padding:48px 24px 0;max-width:1100px;margin:auto}h1{font-size:40px;letter-spacing:-.02em;margin:0 0 6px}
header p{color:var(--mut);margin:0 0 28px;max-width:640px}
nav{display:flex;gap:4px;border-bottom:1px solid var(--line);max-width:1100px;margin:auto;padding:0 24px;overflow-x:auto}
nav button{background:none;border:0;color:var(--mut);font:inherit;padding:10px 14px;cursor:pointer;border-bottom:2px solid transparent;white-space:nowrap}
nav button span{font-size:12px;opacity:.7}nav button.on{color:var(--fg);border-color:var(--acc)}
main{max-width:1100px;margin:auto;padding:24px}.panel{display:none}.panel.on{display:block}
h2{font-size:13px;text-transform:uppercase;letter-spacing:.08em;color:var(--mut);margin:32px 0 12px}h2 span{color:var(--acc)}
.shelf.library h2{color:var(--fg)}h3{font-size:18px;margin:36px 0 6px;padding-top:20px;border-top:1px solid var(--line)}
a{color:var(--acc)}img{max-width:100%;border:1px solid var(--line);border-radius:8px;display:block;margin:8px 0}
td img{max-width:160px}td:first-child{width:56px;white-space:nowrap}table{border-collapse:collapse;width:100%}td,th{border-bottom:1px solid var(--line);padding:6px;text-align:left;vertical-align:top}
code{background:var(--card);padding:1px 5px;border-radius:4px;font-size:13px}pre{background:var(--card);padding:12px;border-radius:8px;overflow:auto}
details{margin-top:40px;border-top:1px solid var(--line);padding-top:12px}summary{cursor:pointer;color:var(--mut)}
.empty{color:var(--mut)}
"""
js = """
const b=[...document.querySelectorAll('nav button')];function show(k){b.forEach(x=>x.classList.toggle('on',x.dataset.tab==k));
document.querySelectorAll('.panel').forEach(p=>p.classList.toggle('on',p.id==k));history.replaceState(null,'','#tab='+k)}
b.forEach(x=>x.onclick=()=>show(x.dataset.tab));show(location.hash.replace('#tab=','')||'code');
"""
page = f"""<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>References</title><style>{css}</style></head><body>
<header><h1>References</h1><p>Real work our agents copy from. Approved items sit on top; candidates wait for Roi's yes.
Source of truth: <code>setup/skills/refs</code>. Tab counts read approved·waiting.</p></header>
<nav>{''.join(tabs)}</nav><main>{''.join(panels)}</main><script>{js}</script></body></html>"""
(OUT / "index.html").write_text(page)
print(OUT / "index.html")
