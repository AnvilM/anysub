#!/usr/bin/env python3
"""Documentation checker. Python 3.9+, standard library only.

  python3 tools/docscheck.py                 check all documentation (exit 1 on errors)
  python3 tools/docscheck.py affected [FILE...]
                                             documents whose `covers` match the files (accepted decisions included);
                                             without FILE: files changed in git (`git diff HEAD`)
  python3 tools/docscheck.py decisions       regenerate docs/decisions/INDEX.md
  python3 tools/docscheck.py decisions new TITLE
                                             create docs/decisions/ADR-nnnn.md with the next free number

Run from anywhere; paths are relative to the repository root. The rules are in AGENTS.md.
"""
import datetime
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SECTIONS = ["Purpose", "Boundaries", "Interfaces", "Dependencies", "Invariants", "Failure behavior", "Code map", "Topics"]
BAD_TOPIC_NAMES = {"api.md", "models.md", "overview.md"}
MODULE_LIMIT, TOPIC_LIMIT = 150, 300
STATUSES = {"skeleton", "active"}
NUMBERED_OK = {"docs/spec.md"}
ARCH_TESTS = "internal/archtest/"
DEC_DIR = ROOT / "docs" / "decisions"
DEC_FILE_RE = re.compile(r"ADR-\d{4}\.md")
DEC_REF_RE = re.compile(r"\bADR-(\d+)\b")
DEC_FIELDS = ("What", "Why", "Rejected")
DEC_STATUSES = {"accepted", "superseded"}
DEC_LIMIT = 30           # lines in one decision file
DEC_PER_FILE_LIMIT = 3   # accepted decisions that may cover the same file

errors, warnings = [], []


def err(path, msg):
    errors.append(f"ERROR {path}: {msg}")


def warn(path, msg):
    warnings.append(f"WARN  {path}: {msg}")


def rel(p):
    return p.relative_to(ROOT).as_posix()


def all_files():
    return sorted(rel(p) for p in ROOT.rglob("*") if p.is_file() and ".git" not in p.parts)


def glob_match(pattern, path):
    rx = re.escape(pattern).replace(r"\*\*", ".*").replace(r"\*", "[^/]*").replace(r"\?", "[^/]")
    return re.fullmatch(rx, path) is not None


def front_matter(text):
    m = re.match(r"---\n(.*?)\n---\n", text, re.S)
    if not m:
        return None
    fm = {}
    for line in m.group(1).splitlines():
        k, _, v = line.partition(":")
        fm[k.strip()] = re.sub(r"\s+#.*$", "", v).strip()
    if "covers" in fm:
        fm["covers"] = [c.strip() for c in fm["covers"].strip("[]").split(",") if c.strip()]
    return fm


def strip_code(text):
    return re.sub(r"^```.*?^```", "", text, flags=re.S | re.M)


def slug(heading):
    h = re.sub(r"[`*_]", "", heading.strip().lower())
    return re.sub(r"\s", "-", re.sub(r"[^\w\s-]", "", h))


def anchors(path, cache={}):
    if path not in cache:
        text = strip_code(path.read_text(encoding="utf-8"))
        cache[path] = {slug(m) for m in re.findall(r"^#+\s+(.*)$", text, re.M)}
    return cache[path]


def sections(text):
    """Section name -> body, for `## ` headings outside code blocks."""
    parts = re.split(r"^## (.*)$", strip_code(text), flags=re.M)
    return list(zip(parts[1::2], parts[2::2]))


def check_markdown(path, text):
    code_free = strip_code(text)
    if rel(path) not in NUMBERED_OK and re.search(r"^#+\s+\d+[.)]?\s", code_free, re.M):
        err(rel(path), "numbered heading")
    for target in re.findall(r"\]\(([^)\s]+)\)", code_free):
        if re.match(r"[a-z]+:", target):
            continue
        file_part, _, anchor = target.partition("#")
        dest = (path.parent / file_part).resolve() if file_part else path
        if not dest.is_file():
            err(rel(path), f"broken link {target}")
        elif anchor and dest.suffix == ".md" and anchor not in anchors(dest):
            err(rel(path), f"broken anchor {target}")


def check_covers(path, fm, files):
    if not fm or not fm.get("covers"):
        err(path, "front matter has no `covers`")
        return
    for pat in fm["covers"]:
        if not any(glob_match(pat, f) for f in files):
            err(path, f"covers `{pat}` matches no file")


def agents_table():
    """Component name -> path and invariant prefix, from the table of AGENTS.md."""
    text = (ROOT / "AGENTS.md").read_text(encoding="utf-8")
    rows = {}
    for m in re.finditer(r"^\| (\w+) \| ([\w/]+) \| ([A-Z]{3}) \|", text, re.M):
        rows[m.group(1)] = {"path": m.group(2), "id": m.group(3)}
    return rows


def module_docs():
    return sorted(p for p in ROOT.rglob("MODULE.md") if ".git" not in p.parts)


def check_component(path, table, files, defined):
    cdir = path.parent
    p = rel(path)
    text = path.read_text(encoding="utf-8")
    fm = front_matter(text)
    if not fm:
        return err(p, "no front matter")
    for key in ("component", "id", "status", "covers"):
        if key not in fm:
            err(p, f"front matter has no `{key}`")
    name = fm.get("component", "")
    row = table.get(name)
    if not row:
        err(p, "component is not in the table of AGENTS.md")
    else:
        if row["path"] != rel(cdir):
            err(p, f"directory is {rel(cdir)!r}, AGENTS.md says {row['path']!r}")
        if row["id"] != fm.get("id"):
            err(p, f"`id` is {fm.get('id')!r}, AGENTS.md says {row['id']!r}")
    if fm.get("status") not in STATUSES:
        err(p, f"`status` is {fm.get('status')!r}, expected one of {sorted(STATUSES)}")
    check_covers(p, fm, files)
    n_lines = len(text.splitlines())
    if n_lines > MODULE_LIMIT:
        err(p, f"{n_lines} lines, limit {MODULE_LIMIT}")

    secs = sections(text)
    names = [s for s, _ in secs]
    if names != SECTIONS:
        err(p, f"sections are {names}, expected {SECTIONS}")
    body = dict(secs)

    prefix = fm.get("id", "")
    seen = set()
    for m in re.finditer(r"^- ([A-Z]{3})-(\d+):", body.get("Invariants", ""), re.M):
        inv = f"{m.group(1)}-{m.group(2)}"
        if m.group(1) != prefix:
            err(p, f"invariant {inv} does not use the prefix {prefix}")
        if inv in seen:
            err(p, f"invariant {inv} is defined twice")
        seen.add(inv)
    defined[prefix] = (rel(cdir), seen, fm.get("status"))

    for token in re.findall(r"`([\w./*-]+)`", body.get("Code map", "")):
        if re.search(r"\.(go|kt|sh|json|yaml)$|/\*$", token) and not list(cdir.glob(token)):
            err(p, f"Code map path `{token}` does not exist")

    listed = set(re.findall(r"(?<![\w/.])(docs/[\w.-]+\.md)", body.get("Topics", "")))
    existing = {f"docs/{f.name}" for f in (cdir / "docs").glob("*.md")} if (cdir / "docs").is_dir() else set()
    for t in sorted(listed - existing):
        err(p, f"Topics lists `{t}`, file does not exist")
    for t in sorted(existing - listed):
        err(p, f"`{t}` is not listed in Topics")

    for t in sorted(existing):
        tp = cdir / t
        tt = tp.read_text(encoding="utf-8")
        if tp.name in BAD_TOPIC_NAMES:
            err(rel(tp), "forbidden topic file name")
        check_covers(rel(tp), front_matter(tt), files)
        if len(tt.splitlines()) > TOPIC_LIMIT:
            err(rel(tp), f"more than {TOPIC_LIMIT} lines")


def check_inv_refs(files, defined):
    used = set()
    for f in files:
        if not f.endswith((".go", ".kt")):
            continue
        text = (ROOT / f).read_text(encoding="utf-8")
        for m in re.finditer(r"INV ([A-Z]{3})-(\d+)", text):
            inv = f"{m.group(1)}-{m.group(2)}"
            used.add(inv)
            if m.group(1) not in defined:
                err(f, f"`INV {inv}`: unknown invariant prefix")
                continue
            path, ids, _ = defined[m.group(1)]
            if not f.startswith((path + "/", ARCH_TESTS)):
                err(f, f"`INV {inv}` belongs to component {path}")
            elif inv not in ids:
                err(f, f"`INV {inv}` is not defined in MODULE.md")
    for path, ids, status in defined.values():
        if status != "active":
            continue
        for inv in sorted(ids - used, key=lambda s: int(s.split("-")[1])):
            warn(f"{path}/MODULE.md", f"invariant {inv} has no `INV {inv}` comment in code")


def doc_files():
    topics = [f for m in module_docs() for f in sorted((m.parent / "docs").glob("*.md"))]
    return [ROOT / "AGENTS.md", ROOT / "README.md", *sorted(ROOT.glob("docs/**/*.md")), *module_docs(), *topics]


def load_decisions():
    """Decision ID -> (path, front matter, text)."""
    found = {}
    for p in sorted(DEC_DIR.iterdir()) if DEC_DIR.is_dir() else []:
        if DEC_FILE_RE.fullmatch(p.name):
            text = p.read_text(encoding="utf-8")
            found[p.stem] = (p, front_matter(text) or {}, text)
    return found


def decision_title(text):
    m = re.search(r"^# ADR-\d+: (.+)$", text, re.M)
    return m.group(1).strip() if m else ""


def render_index(decisions):
    rows = []
    for did, (_, fm, text) in sorted(decisions.items()):
        status = fm.get("status", "?")
        if status == "superseded" and fm.get("superseded-by"):
            status = f"superseded by {fm['superseded-by']}"
        rows.append(f"| [{did}]({did}.md) | {decision_title(text).replace('|', '/')} | {status} |")
    head = (
        "# Decisions index\n\n"
        "Generated by `python3 tools/docscheck.py decisions`. Do not edit by hand and do not read it to find decisions: "
        "`python3 tools/docscheck.py affected` lists the ones that matter for a change.\n\n"
        "| ID | Title | Status |\n|---|---|---|\n"
    )
    return head + "".join(r + "\n" for r in rows)


def check_decisions(files):
    if not DEC_DIR.is_dir():
        return err("docs/decisions", "directory does not exist")
    decisions = load_decisions()
    for p in sorted(DEC_DIR.iterdir()):
        if p.name != "INDEX.md" and not DEC_FILE_RE.fullmatch(p.name):
            err(rel(p), "not a decision file, expected ADR-nnnn.md")

    for did, (p, fm, text) in decisions.items():
        r = rel(p)
        if not fm:
            err(r, "no front matter")
            continue
        n_lines = len(text.splitlines())
        if n_lines > DEC_LIMIT:
            err(r, f"{n_lines} lines, limit {DEC_LIMIT}")
        status = fm.get("status")
        if status not in DEC_STATUSES:
            err(r, f"`status` is {status!r}, expected one of {sorted(DEC_STATUSES)}")
        try:
            datetime.datetime.strptime(fm.get("date", ""), "%Y-%m-%d")
        except ValueError:
            err(r, f"`date` is {fm.get('date')!r}, expected YYYY-MM-DD")
        heading = re.search(r"^# (ADR-\d+): (\S.*)$", text, re.M)
        if not heading or heading.group(1) != did:
            err(r, f"first heading must be `# {did}: <title>`")
        for field in DEC_FIELDS:
            m = re.search(rf"^{field}: (\S.*)$", text, re.M)
            if not m:
                err(r, f"no `{field}:` line")
            elif re.fullmatch(r"<.*>", m.group(1).strip()) or re.search(r"\bTODO\b", m.group(1)):
                err(r, f"`{field}:` is still a placeholder")
        if status == "accepted":
            check_covers(r, fm, files)
            if "superseded-by" in fm:
                err(r, "accepted decision has `superseded-by`")
            for pat in fm.get("covers", []):
                if pat == "**":
                    warn(r, "`covers` is the whole repository: narrow it to the files the decision is about")
        elif status == "superseded":
            sb = fm.get("superseded-by", "")
            if not re.fullmatch(r"ADR-\d{4}", sb) or sb not in decisions:
                err(r, f"`superseded-by` {sb!r} is not an existing decision")
            elif sb == did:
                err(r, "decision is superseded by itself")

    for md in doc_files():
        in_decisions = md.parent == DEC_DIR
        if in_decisions and md.name == "INDEX.md":
            continue
        for m in DEC_REF_RE.finditer(strip_code(md.read_text(encoding="utf-8"))):
            ref = f"ADR-{m.group(1)}"
            if len(m.group(1)) != 4:
                err(rel(md), f"decision reference {ref} must have 4 digits")
            elif ref not in decisions:
                err(rel(md), f"decision {ref} is cited but docs/decisions/{ref}.md does not exist")
            elif not in_decisions and decisions[ref][1].get("status") == "superseded":
                warn(rel(md), f"cites {ref}, which is superseded by {decisions[ref][1].get('superseded-by', '?')}")

    active = {d: fm.get("covers", []) for d, (_, fm, _) in decisions.items() if fm.get("status") == "accepted"}
    groups = {}
    for f in files:
        ids = tuple(d for d, pats in sorted(active.items()) if any(glob_match(x, f) for x in pats))
        if len(ids) > DEC_PER_FILE_LIMIT:
            groups.setdefault(ids, []).append(f)
    for ids, group in groups.items():
        warn("docs/decisions", f"{len(ids)} accepted decisions cover the same files ({', '.join(ids)}), for example {group[0]}: narrow `covers` or merge them")

    index = DEC_DIR / "INDEX.md"
    if not index.is_file():
        err("docs/decisions/INDEX.md", "missing, run `python3 tools/docscheck.py decisions`")
    elif index.read_text(encoding="utf-8") != render_index(decisions):
        err("docs/decisions/INDEX.md", "out of date, run `python3 tools/docscheck.py decisions`")


DEC_SKELETON = """---
status: accepted
date: {date}
covers: [<path>]
---
# {did}: {title}
What: <one or two lines: the choice made>
Why: <the reason, the constraint that forced it>
Rejected: <alternatives and why not>
"""


def decisions_cmd(args):
    DEC_DIR.mkdir(parents=True, exist_ok=True)
    if args[:1] == ["new"]:
        title = " ".join(args[1:]).strip()
        if not title:
            sys.exit("usage: docscheck.py decisions new TITLE")
        did = f"ADR-{max((int(i[4:]) for i in load_decisions()), default=0) + 1:04d}"
        path = DEC_DIR / f"{did}.md"
        path.write_text(DEC_SKELETON.format(date=datetime.date.today().isoformat(), did=did, title=title), encoding="utf-8")
        print(rel(path))
    elif args:
        sys.exit(__doc__)
    (DEC_DIR / "INDEX.md").write_text(render_index(load_decisions()), encoding="utf-8")
    print("docs/decisions/INDEX.md updated")
    return 0


def check_all():
    files = all_files()
    table = agents_table()
    defined = {}
    for doc in module_docs():
        check_component(doc, table, files, defined)
    for name, row in sorted(table.items()):
        if not (ROOT / row["path"] / "MODULE.md").is_file():
            err("AGENTS.md", f"table lists `{name}`, {row['path']}/MODULE.md does not exist")
    check_inv_refs(files, defined)
    for md in doc_files():
        check_markdown(md, md.read_text(encoding="utf-8"))
    check_decisions(files)
    for w in warnings + errors:
        print(w)
    print(f"{len(errors)} error(s), {len(warnings)} warning(s)")
    return 1 if errors else 0


def affected(args):
    if not args:
        out = subprocess.run(["git", "diff", "--name-only", "--relative", "HEAD"], cwd=ROOT, capture_output=True, text=True)
        new = subprocess.run(["git", "ls-files", "--others", "--exclude-standard"], cwd=ROOT, capture_output=True, text=True)
        if out.returncode:
            sys.exit("git failed; pass the changed files as arguments")
        args = (out.stdout + new.stdout).split()
    changed = [Path(a).as_posix().removeprefix("./") for a in args]
    docs = [d for d in doc_files() if d.name != "README.md"]
    for doc in sorted(docs):
        fm = front_matter(doc.read_text(encoding="utf-8")) or {}
        if fm.get("status") == "superseded":
            continue
        hits = [f for f in changed if any(glob_match(c, f) for c in fm.get("covers", []))]
        if hits:
            print(f"{rel(doc)}  <- {', '.join(hits[:3])}{' ...' if len(hits) > 3 else ''}")
    if not changed:
        print("no changed files")
    return 0


if __name__ == "__main__":
    if sys.argv[1:2] == ["affected"]:
        sys.exit(affected(sys.argv[2:]))
    if sys.argv[1:2] == ["decisions"]:
        sys.exit(decisions_cmd(sys.argv[2:]))
    if len(sys.argv) > 1:
        sys.exit(__doc__)
    sys.exit(check_all())
