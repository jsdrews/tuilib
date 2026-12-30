#!/usr/bin/env python3
# /// script
# requires-python = ">=3.11"
# dependencies = ["pyyaml"]
# ///
"""Generate tuilib's OKF v0.3 bundle in kb/ from the repo.

    uv run scripts/kb/generate.py               # rewrite kb/
    uv run scripts/kb/generate.py --check       # exit 1 if kb/ is stale
    uv run scripts/kb/generate.py --ref v0.50.0 # pin source links to a tag

Two kinds of concept come out of it:

  * extracted: glossary terms, rules, anti-patterns, Go packages, examples and
    documentation pages, lifted mechanically from the repo. generated.by is
    this script.
  * authored: concepts.yaml, hand-written framing prose plus verbatim excerpts.
    generated.by is the agent that wrote the prose.

Source links are pinned to a tag (x-tuilib-version on kb/index.md), not a
commit: a committed bundle can't name the commit that contains it. The release
job re-pins to the tag it is about to create.

generated.at is kept when a concept's content is unchanged apart from the
pinned ref, because OKF says `at` is the last meaningful change; a re-pin
must not drop human reviews out of date. verified events are carried over.
"""

from __future__ import annotations

import argparse
import posixpath
import re
import subprocess
import sys
from dataclasses import dataclass, field
from datetime import datetime, timezone
from pathlib import Path

import yaml

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
BUNDLE = ROOT / "kb"
GH = "https://github.com/jsdrews/tuilib"
MODULE = "github.com/jsdrews/tuilib"
NOW = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
GEN_ACTOR = "okfgen/0.2"
REF_KEY = "x-tuilib-version"
REF = ""  # set in main

SPEC = yaml.safe_load((HERE / "concepts.yaml").read_text())


def sh(args, ok_fail=False):
    r = subprocess.run(args, cwd=ROOT, capture_output=True, text=True)
    if r.returncode and not ok_fail:
        raise SystemExit(f"{' '.join(args)} failed:\n{r.stderr}")
    return r.stdout


def gh_url(rel, kind="blob", anchor=""):
    return f"{GH}/{kind}/{REF}/{rel}{anchor}"


def slugify(s, words=None):
    s = re.sub(r"`|\*", "", s).lower()
    s = re.sub(r"[^a-z0-9]+", "-", s).strip("-")
    if words:
        s = "-".join(s.split("-")[:words])
    return s or "x"


def plain(s):
    """Markdown → plain one-liner, for descriptions."""
    s = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", s)
    s = re.sub(r"[*_]{1,2}([^*_]+)[*_]{1,2}", r"\1", s)
    return " ".join(s.split())


def first_sentence(s, limit=300):
    s = plain(s)
    m = re.match(r"(.+?[.!?])(\s|$)", s)
    out = m.group(1) if m else s
    return out if len(out) <= limit else out[: limit - 1].rstrip() + "…"


def read(rel):
    return (ROOT / rel).read_text()


# ---------------------------------------------------------------- concepts


@dataclass
class Concept:
    path: str  # bundle-relative, e.g. "packages/pkg-table.md"
    fm: dict
    body: str
    actor: str = GEN_ACTOR
    sources: list = field(default_factory=list)
    extra: dict = field(default_factory=dict)  # x- keys


CONCEPTS: dict[str, Concept] = {}
FILEMAP: dict[str, str] = {}  # repo-rel file or dir -> bundle path


def add(c: Concept):
    if c.path in CONCEPTS:
        raise SystemExit(f"duplicate concept path {c.path}")
    CONCEPTS[c.path] = c
    return c


def link(path, anchor=""):
    return f"/{path}{anchor}"


def source_entry(rel, title=None):
    return {"id": slugify(f"tuilib-{rel}"), "resource": gh_url(rel), "title": title or f"tuilib: {rel} @ {REF}"}


# ---------------------------------------------------------------- markdown helpers

LINK_RE = re.compile(r"(!?)\[([^\]]*)\]\(([^)\s]+)((?:\s+\"[^\"]*\")?)\)")
SCHEME_RE = re.compile(r"^[a-zA-Z][a-zA-Z0-9+.-]*:")
FENCE_RE = re.compile(r"^\s*(```|~~~)")
SNIPPET_RE = re.compile(r'^(\s*)--8<-- "([^"]+)"\s*$')


def rewrite_links(text, src_rel, self_path=None):
    """Point every relative link at a bundle concept when the target is one,
    otherwise at GitHub pinned to REF. A link that resolves outside the repo
    is left as written: OKF permits broken links, and a guessed URL is worse."""
    out, fence = [], False

    def fix(m):
        bang, label, target, title = m.groups()
        if SCHEME_RE.match(target) or target.startswith("/"):
            return m.group(0)
        anchor = ""
        if "#" in target:
            target, a = target.split("#", 1)
            anchor = "#" + a
        if not target:
            if self_path and self_path == FILEMAP.get(src_rel):
                return m.group(0)
            target_rel = src_rel
        else:
            target_rel = posixpath.normpath(posixpath.join(posixpath.dirname(src_rel), target))
        if target_rel.startswith(".."):
            return m.group(0)
        key = target_rel.rstrip("/")
        if key in FILEMAP and not bang:
            new = link(FILEMAP[key], anchor)
        else:
            kind = "tree" if (ROOT / target_rel).is_dir() else "blob"
            new = gh_url(key, kind, anchor)
        return f"{bang}[{label}]({new}{title})"

    for line in text.split("\n"):
        if FENCE_RE.match(line):
            fence = not fence
            out.append(line)
            continue
        out.append(line if fence else LINK_RE.sub(fix, line))
    return "\n".join(out)


def expand_snippets(text):
    """Inline zensical `--8<-- "path"` includes, which only the docs site
    resolves. The included files are compiled in CI, so this is code an agent
    can copy."""
    out = []
    for line in text.split("\n"):
        m = SNIPPET_RE.match(line)
        if m and (ROOT / m.group(2)).is_file():
            out.append(read(m.group(2)).rstrip("\n"))
        else:
            out.append(line)
    return "\n".join(out)


def heading_level(line):
    m = re.match(r"^(#{1,6})\s", line)
    return len(m.group(1)) if m else 0


def split_lines_with_fences(text):
    """Yield (line, in_fence) so headings inside code blocks aren't headings."""
    fence = False
    for line in text.split("\n"):
        if FENCE_RE.match(line):
            fence = not fence
            yield line, True
            continue
        yield line, fence


def extract_section(text, heading, skip=()):
    """The body of `heading` (exact line) up to the next heading at the same or
    a higher level, with `skip` subsections (and their subtrees) removed."""
    lines = list(split_lines_with_fences(text))
    start = next((i for i, (l, f) in enumerate(lines) if not f and l.strip() == heading), None)
    if start is None:
        raise SystemExit(f"heading not found: {heading!r}")
    lvl = heading_level(heading)
    body, skipping = [], None
    for line, fence in lines[start + 1 :]:
        hl = 0 if fence else heading_level(line)
        if hl and hl <= lvl:
            break
        if skipping is not None:
            if hl and hl <= skipping:
                skipping = None
            else:
                continue
        if hl and line.strip() in skip:
            skipping = hl
            continue
        body.append(line)
    return lvl, "\n".join(body).strip("\n")


def shift_headings(text, by):
    out = []
    for line, fence in split_lines_with_fences(text):
        hl = 0 if fence else heading_level(line)
        if hl:
            line = "#" * max(1, min(6, hl + by)) + line[hl:]
        out.append(line)
    return "\n".join(out)


# ---------------------------------------------------------------- frontmatter + render


def dump_fm(d):
    return yaml.safe_dump(d, sort_keys=False, allow_unicode=True, width=1000).strip()


def split_fm(text):
    if not text.startswith("---\n"):
        return {}, text
    end = text.index("\n---", 4)
    return yaml.safe_load(text[4:end]) or {}, text[end + 4 :]


def render(c: Concept, at, verified=None):
    fm = {"type": c.fm["type"]}
    for k in ("title", "description", "resource", "tags", "status", "superseded_by"):
        if c.fm.get(k):
            fm[k] = c.fm[k]
    fm["generated"] = {"by": c.actor, "at": at}
    if verified:
        fm["verified"] = verified
    seen, uniq = set(), []
    for s in c.sources + c.fm.get("sources", []):
        if s["id"] not in seen:
            seen.add(s["id"])
            uniq.append(s)
    if uniq:
        fm["sources"] = uniq
    fm.update(c.extra)
    return f"---\n{dump_fm(fm)}\n---\n\n{c.body.strip()}\n"


OLD_REF = ""  # the ref the bundle on disk is pinned to


def meaningful(text):
    """Text with the parts that don't count as a meaningful change removed:
    the generated/verified blocks and the ref source links are pinned to."""
    fm, body = split_fm(text)
    fm.pop("generated", None)
    fm.pop("verified", None)
    text = dump_fm(fm) + body
    for r in {OLD_REF, REF} - {""}:
        text = re.sub(rf"(?<![\w.]){re.escape(r)}(?!\w|\.\d)", "REF", text)
    return text


def render_with_history(rel, c, old):
    if old is None:
        return render(c, NOW)
    old_fm, _ = split_fm(old)
    verified = old_fm.get("verified")
    at = NOW
    prev = (old_fm.get("generated") or {}).get("at")
    if prev and meaningful(old) == meaningful(render(c, NOW, verified)):
        at = prev
    return render(c, at, verified)


# ---------------------------------------------------------------- glossary


def parse_glossary(text):
    entries, section = [], None
    lines = text.split("\n")
    i = 0
    while i < len(lines):
        line = lines[i]
        m = re.match(r"^###\s+(.*)", line)
        if m:
            section = m.group(1).strip()
            i += 1
            continue
        m = re.match(r"^\*\*(.+?)\*\*\s*(?:\(([^)]*)\))?:\s*$", line)
        if m and section:
            term, qual = m.group(1), m.group(2)
            i += 1
            block = []
            while i < len(lines) and lines[i].strip() and not re.match(r"^(\*\*|#)", lines[i]):
                block.append(lines[i])
                i += 1
            definition = " ".join(b for b in block if not b.startswith("_Avoid_"))
            avoid = " ".join(b[len("_Avoid_:") :].strip() for b in block if b.startswith("_Avoid_"))
            entries.append(dict(term=term, qual=qual, section=section, definition=definition, avoid=avoid))
            continue
        i += 1
    return entries


def autolink(text, terms, self_slug, case_insensitive):
    """Link the first mention of each other glossary term. Inline code is left
    alone: `menu` in backticks is an identifier, not the term."""
    done = set()
    parts = re.split(r"(`[^`]*`|\[[^\]]*\]\([^)]*\))", text)
    for name, slug, path in sorted(terms, key=lambda t: -len(t[0])):
        if slug == self_slug or path in done:
            continue
        flags = re.I if case_insensitive else 0
        pat = re.compile(r"(?<![\w/\-\[])(" + re.escape(name) + r"(?:s|es)?)(?![\w\-])", flags)
        for idx, part in enumerate(parts):
            if part.startswith("`") or part.startswith("["):
                continue
            m = pat.search(part)
            if m:
                parts[idx] = part[: m.start()] + f"[{m.group(1)}]({link(path)})" + part[m.end() :]
                done.add(path)
                parts = re.split(r"(`[^`]*`|\[[^\]]*\]\([^)]*\))", "".join(parts))
                break
    return "".join(parts)


def build_glossary():
    entries = parse_glossary(read("CONTEXT.md"))
    counts = {}
    for e in entries:
        counts[e["term"]] = counts.get(e["term"], 0) + 1
    for e in entries:
        slug = slugify(e["term"] + (f" {e['qual']}" if e["qual"] else ""))
        if counts[e["term"]] > 1:
            slug = f"{slug}-{slugify(e['section'], 3)}"
        e["slug"] = slug
        e["path"] = f"glossary/{slug}.md"

    notes = SPEC.get("glossary_notes", {})
    terms = [(e["term"], e["slug"], e["path"]) for e in entries]
    for e in entries:
        title = e["term"] + (f" ({e['qual']})" if e["qual"] else "")
        others = [(t, s, p) for (t, s, p) in terms if t != e["term"] or s == e["slug"]]
        # Words collide across sections ("line" is a data shape and a border),
        # so lowercase mentions link only within the term's own section.
        sect = {x["path"] for x in entries if x["section"] == e["section"]}
        text = autolink(e["definition"], [t for t in others if t[2] in sect], e["slug"], True)
        text = autolink(text, [t for t in others if t[2] not in sect], e["slug"], False)
        body = [f"# {title}", "", text]
        if e["avoid"]:
            body += ["", f"**Avoid:** {e['avoid']}"]
        if e["path"] in notes:
            body += ["", notes[e["path"]].strip()]
        body += ["", f"Glossary section: {e['section']}. From [CONTEXT.md]({gh_url('CONTEXT.md')})."]
        add(Concept(
            path=e["path"],
            fm={"type": "Glossary Term", "title": title, "description": first_sentence(e["definition"]),
                "tags": ["glossary", "tuilib", slugify(e["section"])]},
            body="\n".join(body),
            sources=[source_entry("CONTEXT.md", "tuilib glossary (CONTEXT.md)")],
        ))


# ---------------------------------------------------------------- rules & anti-patterns


def dedent_block(lines):
    rest = [l for l in lines[1:] if l.strip()]
    ind = min((len(l) - len(l.lstrip(" ")) for l in rest), default=0)
    return "\n".join([lines[0]] + [l[ind:] if l.strip() else "" for l in lines[1:]])


def list_items(text, start_heading, item_re):
    """Split the section under start_heading into top-level items matching
    item_re (each item runs until the next one or the next heading)."""
    _, sect = extract_section(text, start_heading)
    items, cur = [], None
    for line, fence in split_lines_with_fences(sect):
        m = None if fence else item_re.match(line)
        if m:
            if cur:
                items.append(cur)
            cur = {"m": m, "lines": [line]}
        elif cur is not None:
            if not fence and heading_level(line):
                items.append(cur)
                cur = None
            else:
                cur["lines"].append(line)
    if cur:
        items.append(cur)
    return items


def add_item_concepts(src, heading, item_re, folder, ctype, numbered, tags):
    text = read(src)
    for it in list_items(text, heading, item_re):
        num = it["m"].group("num") if numbered else None
        # A bold title can wrap onto the next line, so read it from the joined text.
        joined = " ".join(l.strip() for l in it["lines"])
        bold = re.search(r"\*\*(.+?)\*\*", joined).group(1).strip()
        title = plain(bold).rstrip(".")
        block = dedent_block(it["lines"]).strip()
        block = re.sub(r"^(\d+\.|-)\s+", "", block, count=1)
        slug = (f"rule-{num}-" if num else "") + slugify(title, 7)
        full_title = f"Rule {num}: {title}" if num else title
        body = f"# {full_title}\n\n{rewrite_links(block, src)}\n\nFrom [{src}]({gh_url(src)})."
        add(Concept(path=f"{folder}/{slug}.md",
                    fm={"type": ctype, "title": full_title, "description": first_sentence(bold),
                        "tags": tags + ["tuilib"]},
                    body=body,
                    sources=[source_entry(src)]))


RULE_FILE = re.compile(r"^\.agents/rules/(\d+)-[a-z0-9-]+\.md$")
RULE_H1 = re.compile(r"^# Rule (\d+): (.+)$", re.M)


def rule_files():
    """(repo path, number, title) for each .agents/rules/NN-slug.md, in order."""
    out = []
    for f in sorted(ROOT.glob(".agents/rules/*.md")):
        rel = f.relative_to(ROOT).as_posix()
        if RULE_FILE.match(rel):
            m = RULE_H1.search(f.read_text())
            if not m:
                raise SystemExit(f"{rel}: first heading must be '# Rule N: Title'")
            out.append((rel, int(m.group(1)), m.group(2).strip()))
    return out


def rule_path(num, title):
    return f"rules/rule-{num}-{slugify(plain(title).rstrip('.'), 7)}.md"


def build_rules():
    for rel, num, title in rule_files():
        text = read(rel)
        body = text[RULE_H1.search(text).end():].strip()
        title = plain(title).rstrip(".")
        full_title = f"Rule {num}: {title}"
        add(Concept(path=rule_path(num, title),
                    fm={"type": "Library Rule", "title": full_title, "description": first_sentence(title),
                        "tags": ["rule", "tuilib"]},
                    body=f"# {full_title}\n\n{rewrite_links(body, rel)}\n\nFrom [{rel}]({gh_url(rel)}).",
                    sources=[source_entry(rel)]))
    add_item_concepts(".agents/rules/anti-patterns.md", "# Anti-patterns", re.compile(r"^- \*\*"),
                      "anti-patterns", "Anti-pattern", False, ["anti-pattern"])


# ---------------------------------------------------------------- go packages

STD_RE = re.compile(r"^[^./]+(/|$)")


def go_packages():
    out = sh(["go", "list", "-f", "{{.ImportPath}}\t{{.Name}}\t{{.Dir}}\t{{join .Imports \" \"}}", "./..."])
    pkgs = []
    for line in out.strip().split("\n"):
        ip, name, d, imports = (line.split("\t") + [""])[:4]
        rel = Path(d).resolve().relative_to(ROOT).as_posix()
        pkgs.append(dict(ip=ip, name=name, rel=rel, imports=imports.split()))
    return pkgs


def go_doc(ip, short=False):
    # Fails for test-only packages, which have no documentation to show.
    return sh(["go", "doc"] + (["-short"] if short else []) + [ip], ok_fail=True)


def package_comment(ip):
    lines = go_doc(ip).split("\n")
    if lines and lines[0].startswith("package "):
        lines = lines[1:]
    out = []
    for l in lines:
        if re.match(r"^(func|type|const|var) ", l):
            break
        out.append(l)
    # Go doc headings ("# The model") would collide with the concept's own H1.
    return re.sub(r"^# ", "### ", "\n".join(out).strip(), flags=re.M)


def pkg_path(rel):
    return f"packages/{rel.replace('/', '-')}.md"


def mentions(rel):
    """Rules and anti-patterns that name the package (pkg/list, pkg/list/mark.go)."""
    pat = re.compile(r"(?<![\w/.-])" + re.escape(rel) + r"(?![\w-])")
    hits = [c for c in CONCEPTS.values()
            if c.fm["type"] in ("Library Rule", "Anti-pattern") and pat.search(c.body)]
    def order(c):
        m = re.match(r"Rule (\d+):", c.fm["title"])
        return (c.fm["type"] != "Library Rule", int(m.group(1)) if m else 0, c.path)

    return sorted(hits, key=order)


def component_docs():
    out = {}
    aliases = SPEC.get("component_docs", {})
    for f in sorted((ROOT / "docs/components").glob("*.md")):
        if f.stem == "index":
            continue
        for rel in aliases.get(f.stem, [f"pkg/{f.stem}"]):
            out.setdefault(rel, []).append(f"docs/components/{f.name}")
    return out


EXT_USERS: dict[str, set] = {}  # external concept path -> {package rel}


def build_packages(pkgs):
    ext = SPEC["externals_by_module"]
    lib = {p["ip"]: p for p in pkgs if not p["rel"].startswith("examples")}
    for p in lib.values():
        FILEMAP[p["rel"]] = pkg_path(p["rel"])
    importers = {}
    for p in pkgs:
        for i in p["imports"]:
            importers.setdefault(i, []).append(p)
    guides = component_docs()

    def names(lst):
        return ", ".join(f"[{x['rel']}]({link(FILEMAP[x['rel']])})" for x in lst if x["rel"] in FILEMAP)

    for ip, p in lib.items():
        rel = p["rel"]
        path = pkg_path(rel)
        doc = package_comment(ip) or "_No package documentation._"
        doc = rewrite_links(doc, rel + "/doc.go")
        kind = "Go Command" if p["name"] == "main" else "Go Package"
        body = [f"# {rel}", "", f"{'Command' if kind == 'Go Command' else 'Package'} `{ip}`.", ""]
        body += ["## Package documentation", "", doc, ""]

        own = [lib[i] for i in p["imports"] if i in lib]
        third = [i for i in p["imports"] if i not in lib and not STD_RE.match(i)]
        users = sorted((x for x in importers.get(ip, []) if not x["rel"].startswith("examples")),
                       key=lambda x: x["rel"])
        demos = sorted({x["rel"] for x in importers.get(ip, []) if x["rel"].startswith("examples")})
        dep = []
        if own:
            dep.append(f"It imports {names(own)}.")
        if third:
            rendered = []
            for t in third:
                mod = next((m for m in ext if t == m or t.startswith(m + "/")), None)
                rendered.append(f"[`{t}`]({link(ext[mod])})" if mod else f"`{t}`")
                if mod:
                    EXT_USERS.setdefault(ext[mod], set()).add(rel)
            dep.append("Third-party imports: " + ", ".join(rendered) + ".")
        if users:
            dep.append(f"Imported by {names(users)}.")
        if demos:
            dep.append("Used by the examples " + ", ".join(f"[{d}]({link(FILEMAP[d])})" for d in demos) + ".")
        if dep:
            body += ["## Dependencies", "", " ".join(dep), ""]

        rules = mentions(rel)
        if rules or rel in guides:
            body += ["## Guidance", ""]
            for g in guides.get(rel, []):
                body.append(f"- Component guide: [{CONCEPT_TITLES.get(FILEMAP[g], g)}]({link(FILEMAP[g])})")
            for c in rules:
                body.append(f"- {c.fm['type']}: [{c.fm['title']}]({link(c.path)})")
            body.append("")
        if kind == "Go Package":
            api = go_doc(ip, short=True).strip()
            if api:
                body += ["## Exported API", "", "```go", api, "```", ""]
        body += [f"Source: [{rel}]({gh_url(rel, 'tree')}) at {REF}."]
        add(Concept(path=path,
                    fm={"type": kind, "title": rel,
                        "description": first_sentence(doc) if not doc.startswith("_No") else f"Go package {ip}.",
                        "resource": gh_url(rel, "tree"), "tags": ["go-package" if kind == "Go Package" else "go-command", "tuilib"]},
                    body="\n".join(body),
                    sources=[{"id": slugify(f"tuilib-{rel}-source"), "resource": gh_url(rel, "tree"),
                              "title": f"{ip} source @ {REF}"}],
                    extra={"x-okfgen-import-path": ip}))


# ---------------------------------------------------------------- examples


def register_examples(pkgs):
    for p in pkgs:
        if p["rel"].startswith("examples"):
            FILEMAP[p["rel"]] = f"examples/{p['rel'][len('examples/'):].replace('/', '-')}.md"


def build_examples(pkgs):
    for p in pkgs:
        if not p["rel"].startswith("examples"):
            continue
        doc = package_comment(p["ip"]) or "_No package documentation._"
        uses = [i[len(MODULE) + 1 :] for i in p["imports"] if i.startswith(MODULE + "/pkg/")]
        files = sorted(x.name for x in (ROOT / p["rel"]).glob("*.go") if not x.name.endswith("_test.go"))
        body = [f"# {p['rel']}", "", rewrite_links(doc, p["rel"] + "/main.go"), ""]
        if uses:
            body += ["It builds on " + ", ".join(f"[{u}]({link(pkg_path(u))})" for u in uses) + ".", ""]
        body += [f"Run it with `go run ./{p['rel']}` from the tuilib repo. Files: "
                 + ", ".join(f"[{x}]({gh_url(p['rel'] + '/' + x)})" for x in files) + "."]
        add(Concept(path=FILEMAP[p["rel"]],
                    fm={"type": "Example Program", "title": p["rel"], "description": first_sentence(doc),
                        "resource": gh_url(p["rel"], "tree"), "tags": ["example", "tuilib"]},
                    body="\n".join(body),
                    sources=[{"id": slugify(f"tuilib-{p['rel']}"), "resource": gh_url(p["rel"], "tree"),
                              "title": f"tuilib {p['rel']} @ {REF}"}]))


# ---------------------------------------------------------------- documentation pages

SINGLE_DOCS = [("README.md", "docs/repo-readme.md"), ("CHANGELOG.md", "docs/changelog.md"),
               (".agents/where-to-look.md", "notes/where-to-look.md"),
               (".agents/layout-cheatsheet.md", "notes/layout-cheatsheet.md")]
CONCEPT_TITLES: dict[str, str] = {}


def register_docs():
    docs = []
    for rel, num, title in rule_files():
        FILEMAP[rel] = rule_path(num, title)
    FILEMAP[".agents/rules/anti-patterns.md"] = "anti-patterns/index.md"
    FILEMAP[".agents/rules"] = "rules/index.md"
    for f in sorted(ROOT.glob("docs/**/*.md")):
        rel = f.relative_to(ROOT).as_posix()
        # index.md is reserved by OKF for directory listings.
        target = re.sub(r"(^|/)index\.md$", r"\1home.md", rel)
        FILEMAP[rel] = target
        docs.append((rel, target))
    for rel, target in SINGLE_DOCS:
        FILEMAP[rel] = target
        docs.append((rel, target))
    FILEMAP["CONTEXT.md"] = "glossary/index.md"
    return docs


def build_docs(docs):
    for rel, target in docs:
        fm_in, text = split_fm(read(rel))
        text = rewrite_links(expand_snippets(text.lstrip("\n")), rel, self_path=target)
        h1 = next((l[2:].strip() for l, f in split_lines_with_fences(text) if not f and l.startswith("# ")), None)
        title = fm_in.get("name") or h1 or posixpath.basename(rel)
        paras = [p for p in re.split(r"\n\s*\n", text)
                 if p.strip() and not p.lstrip().startswith(("#", "```", "|", "-", "!", "<", "Status:"))]
        desc = fm_in.get("description") or (first_sentence(paras[0]) if paras else title)
        status_line = re.search(r"^Status: (.+)$", "\n".join(text.split("\n")[:12]), re.M)
        ctype = "Changelog" if rel == "CHANGELOG.md" else "Design Document" if status_line else "Documentation Page"
        extra = {"x-okfgen-repo-path": rel}
        status = None
        if status_line:
            raw = plain(status_line.group(1))
            extra["x-okfgen-design-status"] = raw
            status = "stable" if re.match(r"(implemented|built)", raw, re.I) else "draft"
        tags = ["docs", "tuilib"] + [slugify(x) for x in Path(rel).parts[1:-1]]
        CONCEPT_TITLES[target] = title
        add(Concept(path=target,
                    fm={"type": ctype, "title": title, "description": desc,
                        "resource": gh_url(rel), "tags": tags, "status": status},
                    body=text, sources=[source_entry(rel)], extra=extra))


# ---------------------------------------------------------------- authored concepts


def module_versions():
    out = sh(["go", "list", "-m", "-f", "{{.Path}}\t{{.Version}}", "all"])
    return dict(l.split("\t") for l in out.strip().split("\n") if "\t" in l)


def build_authored():
    versions = module_versions()
    for c in SPEC["concepts"]:
        path = c["id"] + ".md"
        version = versions.get(c["module"]) if c.get("module") else None
        if c.get("module") and not version:
            raise SystemExit(f"{c['id']}: {c['module']} is not in go.mod")

        def fill(s):
            return s.replace("{version}", version) if version else s

        body = [f"# {c['title']}", "", fill(c.get("body", "").strip())]
        sources = [{k: fill(v) for k, v in s.items()} for s in c.get("sources", [])]
        footnotes = []
        for e in c.get("embed", []):
            f, heading = e["file"], e["heading"]
            lvl, sect = extract_section(read(f), heading, tuple(e.get("skip", [])))
            sect = rewrite_links(shift_headings(sect, 3 - (lvl + 1)), f)
            sid = slugify(f"tuilib-{f}")
            sources.append(source_entry(f))
            label = e.get("as") or plain(heading.lstrip("# "))
            pointer = f"[{f}]({link(FILEMAP[f])})" if f in FILEMAP else f"[{f}]({gh_url(f)})"
            body += ["", f"## {label}", "",
                     f"_Excerpt from {pointer} § {plain(heading.lstrip('# '))} @ {REF}._[^{sid}]", "", sect]
            footnotes.append(f"[^{sid}]: tuilib: {f} @ {REF}")
        if path in EXT_USERS:
            body += ["", "## Imported by", "", "Packages that import it directly: " + ", ".join(
                f"[{rel}]({link(pkg_path(rel))})" for rel in sorted(EXT_USERS[path])) + "."]
        if footnotes:
            body += [""] + sorted(set(footnotes))
        fm = {k: fill(c[k]) if isinstance(c[k], str) else c[k]
              for k in ("type", "title", "description", "tags", "resource", "status", "superseded_by") if k in c}
        extra = dict(c.get("extra", {}))
        if version:
            extra["x-okfgen-version"] = version
        add(Concept(path=path, fm=fm, body="\n".join(body), actor=c.get("actor", SPEC["author_actor"]),
                    sources=sources, extra=extra))


# ---------------------------------------------------------------- indexes


def natural(s):
    return [int(x) if x.isdigit() else x for x in re.split(r"(\d+)", s.lower())]


def build_indexes(root_fm):
    """One index.md per directory: subdirectories first, then concepts, each
    with its description (the progressive-disclosure listing of OKF §8)."""
    dirs = {}
    for p in CONCEPTS:
        parts = p.split("/")
        for i in range(len(parts)):
            d = "/".join(parts[:i])
            dirs.setdefault(d, set())
            dirs[d].add(("file", p) if i == len(parts) - 1 else ("dir", "/".join(parts[: i + 1])))
    ddesc = SPEC["dirs"]
    out = {}
    for d, kids in dirs.items():
        meta = ddesc.get(d, {})
        title = meta.get("title") or (posixpath.basename(d) or SPEC["bundle"]["title"])
        lines = [f"# {title}", ""]
        if meta.get("intro"):
            lines += [meta["intro"].strip(), ""]
        subdirs = sorted(k for t, k in kids if t == "dir")
        files = sorted((k for t, k in kids if t == "file"), key=lambda k: (natural(CONCEPTS[k].fm.get("title", k)), k))
        if subdirs:
            if files:
                lines += ["## Sections", ""]
            for s in subdirs:
                sm = ddesc.get(s, {})
                desc = sm.get("description", "")
                lines.append(f"- [{sm.get('title', posixpath.basename(s))}](./{posixpath.basename(s)}/index.md)"
                             + (f" - {desc}" if desc else ""))
            lines.append("")
        if files:
            if subdirs:
                lines += ["## Concepts", ""]
            for f in files:
                c = CONCEPTS[f]
                lines.append(f"- [{c.fm.get('title', f)}](./{posixpath.basename(f)})"
                             + (f" - {c.fm['description']}" if c.fm.get("description") else ""))
        text = "\n".join(lines).rstrip() + "\n"
        if d == "":
            text = f"---\n{dump_fm(root_fm)}\n---\n\n" + text
        out[f"{d}/index.md" if d else "index.md"] = text
    return out


# ---------------------------------------------------------------- main


def existing():
    files = {}
    if BUNDLE.exists():
        for p in BUNDLE.rglob("*.md"):
            rel = p.relative_to(BUNDLE).as_posix()
            if not rel.startswith(".") and rel != "log.md":
                files[rel] = p.read_text()
    return files


def latest_tag():
    out = sh(["git", "tag", "-l", "v[0-9]*.[0-9]*.[0-9]*", "--sort=-v:refname"]).split()
    return out[0] if out else "main"


def main():
    global REF, OLD_REF
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref", help="tag to pin source links to (default: the one kb/index.md names)")
    ap.add_argument("--check", action="store_true", help="exit 1 if kb/ differs from what would be generated")
    args = ap.parse_args()

    old = existing()
    old_root, _ = split_fm(old.get("index.md", ""))
    OLD_REF = old_root.get(REF_KEY, "")
    REF = args.ref or OLD_REF or latest_tag()

    pkgs = go_packages()
    register_examples(pkgs)
    docs = register_docs()
    for p in pkgs:
        if not p["rel"].startswith("examples"):
            FILEMAP[p["rel"]] = pkg_path(p["rel"])
    build_glossary()
    build_rules()
    build_docs(docs)
    build_packages(pkgs)
    build_examples(pkgs)
    build_authored()

    out = {rel: render_with_history(rel, c, old.get(rel)) for rel, c in CONCEPTS.items()}
    b = SPEC["bundle"]
    root_fm = {**old_root, "okf_version": "0.3", "title": b["title"], "description": b["description"], REF_KEY: REF}
    out.update(build_indexes(root_fm))

    changed = sorted(r for r in out if old.get(r) != out[r])
    removed = sorted(set(old) - set(out))
    if args.check:
        if changed or removed:
            for r in changed:
                print(f"stale: kb/{r}")
            for r in removed:
                print(f"remove: kb/{r}")
            print("kb/ is out of date; run `task kb:generate` and commit the result.", file=sys.stderr)
            sys.exit(1)
        print(f"kb/ is up to date ({len(CONCEPTS)} concepts, links @ {REF})")
        return

    for r in removed:
        (BUNDLE / r).unlink()
    for r in changed:
        dest = BUNDLE / r
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_text(out[r])
    for d in sorted((p for p in BUNDLE.rglob("*") if p.is_dir()), reverse=True):
        if not any(d.iterdir()):
            d.rmdir()
    types = {}
    for c in CONCEPTS.values():
        types[c.fm["type"]] = types.get(c.fm["type"], 0) + 1
    print(f"{len(CONCEPTS)} concepts, links @ {REF}: {len(changed)} written, {len(removed)} removed")
    for t, n in sorted(types.items(), key=lambda x: -x[1]):
        print(f"  {n:4d}  {t}")


if __name__ == "__main__":
    main()
