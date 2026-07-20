#!/usr/bin/env python3
"""Generate a precise goconst site catalog from golangci-lint's own reported sites."""
import subprocess, re, os, collections

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))  # parent of scripts/
CATALOG = os.path.join(REPO, "docs/plans", "2026-07-19-goconst-constants-refactor-catalog.md")

cmd = ["golangci-lint", "run", "--max-issues-per-linter", "0", "--max-same-issues", "0"]
r = subprocess.run(cmd, cwd=REPO, capture_output=True, text=True)
pat = re.compile(r'^(?P<path>[^:\n]+):(?P<line>\d+):(?P<col>\d+):\s+string `(?P<s>[^`]*)` has (?P<n>\d+) occurrences.*?\(goconst\)\s*$')
data = collections.defaultdict(lambda: [0, []])
for ln in r.stdout.splitlines():
    m = pat.match(ln)
    if m:
        s, n, path, line = m.group("s"), int(m.group("n")), m.group("path"), int(m.group("line"))
        data[s][0] = n
        data[s][1].append((os.path.relpath(path, REPO), line))

FIELD_KEYS = {"num","title","state","body","labels","assignee","milestone","author",
    "created","updated","mergeable","full_name","private","stars","forks",
    "open_issues","closed_issues","tag_name","draft","prerelease","published_at",
    "id","name","color","description","protected","can_push","can_merge",
    "status","success","url","content","target","index","type"}

def slug(s):
    return "".join(w.capitalize() for w in re.split(r'[^0-9a-zA-Z]+', s) if w)

def topkg(rel):
    parts = os.path.dirname(rel).split(os.sep)
    if parts and parts[0] == "commands" and len(parts) >= 2:
        return "commands/" + parts[1]
    return os.path.dirname(rel) or "."

entries = []
for s, (n, sites) in data.items():
    test = [x for x in sites if x[0].endswith("_test.go")]
    prod = [x for x in sites if not x[0].endswith("_test.go")]
    pkgs = sorted({topkg(p) for p, _ in sites})
    has_prod = bool(prod)
    in_output_prod = any(topkg(p) == "internal/output" and not p.endswith("_test.go") for p, _ in sites)
    is_arg = bool(re.match(r'^<.+>$', s))
    is_field = in_output_prod or (s in FIELD_KEYS and has_prod)
    cross = len(pkgs) >= 3
    if is_arg:
        grp = ",".join(sorted({p for p in pkgs if p.startswith("commands/")}))
        sec, action, cname = "A", "extract const", "Args" + slug(s)
        detail = "commands/<group>/args.go (%s)" % grp
    elif is_field:
        prefix = "Header" if s[:1].isupper() else "Field"
        sec, action, cname = "B", "extract const (import where used)", prefix + slug(s)
        detail = "internal/output/fields.go"
    elif cross and has_prod:
        sec, action, cname = "C", "extract const", slug(s)
        detail = "internal/constants/ (extend, e.g. field.go)"
    elif not has_prod:
        sec, action, cname = "E", "test-local const", "test" + slug(s)
        detail = "test file / shared test helper"
    else:
        sec, action, cname = "D", "extract const", slug(s)
        detail = "per-package constants.go: " + (pkgs[0] if pkgs else "?")
    entries.append(dict(s=s, n=n, sites=sorted(sites), nprod=len(prod), ntest=len(test),
        scope=("prod" if not test else "test" if not prod else "mixed"),
        pkgs=pkgs, sec=sec, detail=detail, action=action, cname=cname))

entries.sort(key=lambda e: (e["sec"], -e["n"], e["s"]))
total_report_sites = sum(len(e["sites"]) for e in entries)

L = []
L.append("# goconst constants refactor — site catalog")
L.append("")
L.append("**Companion to** `docs/plans/2026-07-19-goconst-constants-refactor-plan.md`.")
L.append("")
L.append("Generated from `golangci-lint run --max-issues-per-linter 0 --max-same-issues 0`. "
         "Every site is a **goconst-reported location** (`path:line`) — the authoritative, noise-free "
         "set of what to fix. `occ` is goconst's total-occurrence count for that string; a string may "
         "be reported at fewer sites than its occurrence count, so when extracting also grep the same "
         "file for any remaining literal of the same value.")
L.append("")
L.append("> **Proposed assignments** — constant names are a heuristic CamelCase slug; refine per package. "
         "`Field*` = lowercase JSON/API field key; `Header*` = capitalized display header; "
         "`Args*` = CLI ArgsUsage placeholder; `test*` = unexported test-fixture constant. "
         "No struct-tag noise (goconst does not flag struct tags).")
L.append("")
L.append("## Summary")
L.append("- unique flagged strings: **%d**" % len(entries))
L.append("- goconst-reported sites: **%d**" % total_report_sites)
sc = collections.Counter(e["scope"] for e in entries)
L.append("- scope: prod %d / test %d / mixed %d" % (sc["prod"], sc["test"], sc["mixed"]))
seccount = collections.Counter(e["sec"] for e in entries)
names = {"A":"ArgsUsage","B":"output field keys/headers","C":"cross-package idents",
         "D":"per-package","E":"test fixtures"}
L.append("- by section: " + ", ".join("%s=%d (%s)" % (k, seccount[k], names[k]) for k in sorted(seccount)))
L.append("")

titles = {
    "A": "## A. ArgsUsage placeholders → `commands/<group>/args.go`",
    "B": "## B. Output field keys / headers → `internal/output/fields.go`",
    "C": "## C. Cross-package identifiers → `internal/constants/`",
    "D": "## D. Per-package constants",
    "E": "## E. Test-fixture data → test-local constants (unexported)",
}
for sec in ["A", "B", "C", "D", "E"]:
    rows = [e for e in entries if e["sec"] == sec]
    if not rows:
        continue
    L.append(titles[sec])
    L.append("")
    L.append("| const | value | occ | scope | pkgs | reported sites (file:line) |")
    L.append("|---|---|---|---|---|---|")
    for e in rows:
        sstr = " ".join("%s:%d" % (p, ln) for p, ln in e["sites"])
        L.append("| `%s` | `%s` | %d | %s | %s | %s |" % (
            e["cname"], e["s"], e["n"], e["scope"], ",".join(e["pkgs"]), sstr))
    L.append("")

filemap = collections.defaultdict(list)
for e in entries:
    for p, ln in e["sites"]:
        filemap[p].append((ln, e["s"], e["action"], e["cname"]))
L.append("## F. Per-file checklist (every reported site, with proposed const)")
L.append("")
for p in sorted(filemap):
    L.append("**%s** (%d)" % (p, len(filemap[p])))
    for ln, s, action, cname in sorted(filemap[p]):
        L.append("- L%d: `%s` → %s (`%s`)" % (ln, s, action, cname))
    L.append("")

with open(CATALOG, "w", encoding="utf-8") as fh:
    fh.write("\n".join(L))
print("unique_strings=%d reported_sites=%d scope=%s sections=%s" % (
    len(entries), total_report_sites, dict(sc), dict(seccount)))
print("wrote %s (%d lines)" % (CATALOG, len(L)))
