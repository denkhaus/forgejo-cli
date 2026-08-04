---
tags: [cli, input-handling, decisions]
---

# Companion `--<field>-file` flags for long-text command input

## Context

Several commands accept long-form markdown/text content via a command-line
string flag: issue/PR bodies and comments, release notes, wiki page content,
and the comments attached to close/reopen/merge. Passing large or shell-special
content (markdown with quotes, backticks, newlines) on the command line is
error-prone for both humans and the LLM agents that dogfood this CLI. As of
this ADR no command supports reading such content from a file or stdin.

The candidate flags split into three tiers by typical content size:

- **Tier 1 (long markdown):** `--body` (issue create/update/comment,
  pr create/update/comment/review), `--note` (release create/update),
  `--content` (wiki create/update)
- **Tier 2 (state-change comments):** `--comment` (issue close/reopen,
  pr close, pr merge)
- **Tier 3 (short one-liners):** descriptions, titles, commit-messages — excluded

## Decision

Add a companion `--<field>-file` flag to every Tier 1 and Tier 2 content flag.
Resolution of a content field follows a fixed ladder, enforced by one shared
helper.

1. **Scope** — Tier 1 + Tier 2 only (15 companion flags). Tier 3 (descriptions,
   titles, commit-messages) is out of scope.
2. **Naming** — companion-per-field: `--body-file` (issue/pr), `--note-file`
   (release, matching the canonical `--note`), `--content-file` (wiki),
   `--comment-file` (close/reopen/merge). Mirrors the `gh` CLI precedent
   (`gh issue --body-file`, `gh release --notes-file`).
3. **Conflict (mutual exclusion)** — if both the inline flag and its file
   companion are set, exit 1 with a clear message. Fail-loud over silent
   precedence; an accidental double-spec in a script or agent must surface.
4. **stdin** — the file flag accepts `-` to read from stdin explicitly. No
   auto-read on pipe (no blocking surprise). `-` is subject to the same
   mutual-exclusion rule as a real path.
5. **Helper** — a single cmd-aware helper
   `shared.ResolveContent(cmd, inlineName, fileFlagName)` performs the
   `IsSet`-based conflict check, reads the file (or stdin for `-`), and returns
   the resolved string. Each command calls it in one line, keeping commands
   thin and the logic tested once (project convention: shared package,
   thin commands).

**Resolution order:** the inline flag and its file companion are mutually
exclusive (both set → error); otherwise the set source provides the value. If
neither is set, existing behaviour is unchanged — the field stays optional and
`--interactive` still fills only genuinely missing fields (a value supplied via
`--*-file` counts as set, so interactive will not re-prompt for it).

Wiki `--content` is base64-encoded on send today; `--content-file` reads raw
markdown and the existing `[]byte(content)` → base64 step is unchanged.

## Consequences

- +15 companion flags across the issue, pr, release, and wiki command groups.
- One new shared helper (`internal/shared`) plus unit tests; each command body
  gains ~1 line.
- Agents and humans pass arbitrary markdown without shell-quoting pain; large
  bodies no longer hit shell argv limits or quoting bugs.
- No behaviour change for existing invocations that use only the inline flag.
