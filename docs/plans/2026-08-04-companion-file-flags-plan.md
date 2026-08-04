# Companion `--<field>-file` flags — implementation plan

- **Tracking issue:** #135
- **Design:** [ADR 0012](../adr/0012-companion-file-flags-for-text-input.md)
- **Created:** 2026-08-04

## Goal

Add a companion `--<field>-file` flag to every Tier 1 + Tier 2 content flag so
long-text content can be read from a file (or stdin via `-`) instead of the
command line. Resolution is centralized in one shared helper.

## Decisions (from ADR 0012)

1. **Scope** — Tier 1 (body/note/content) + Tier 2 (comment); 15 flags total.
2. **Naming** — companion-per-field: `--body-file`, `--note-file`,
   `--content-file`, `--comment-file`.
3. **Conflict** — inline + file both set → exit 1.
4. **stdin** — file flag accepts `-`; no auto-read on pipe.
5. **Helper** — `shared.ResolveContent(cmd, inlineName, fileFlagName)`.

## Phases

### W0 — Foundation: shared helper

- New file `internal/shared/content.go`:
  `func ResolveContent(cmd *cli.Command, inlineName, fileFlagName string) (string, error)`.
- Logic: if both flags `IsSet` → return error (caller exits 1 with a clear
  message naming both flags). If `fileFlagName` set: read file, or read stdin
  when value is `-` (error if stdin is a tty / no input). Else return
  `cmd.String(inlineName)` (empty string when unset → field stays optional).
- Unit tests (`content_test.go`): file path read; `-` reads stdin; conflict
  error; neither set → `""`; file-not-found error; empty file → `""`.
- No `ForgejoService`/`OutputService` change → **`just mocks` not required**.
  (Verify no interface touched.)

### W1 — `issue` group (`--body-file`)

- `issue create`: add `--body-file`, resolve via helper. `--interactive` treats
  a file-supplied body as set (no re-prompt).
- `issue update`: add `--body-file`.
- `issue comment`: add `--body-file`.
- Tests: unit per command; integration creates an issue via `--body-file -`
  (stdin) and verifies the stored body.

### W2 — `pr` group (`--body-file`)

- `pr create`, `pr update`, `pr comment`, `pr review`: add `--body-file`.
- Tests: unit per command; integration exercises `pr create --body-file` and
  `pr comment --body-file -`.

### W3 — `release` + `wiki`

- `release create`, `release update`: add `--note-file` (canonical `--note`;
  the existing `--body` alias is unaffected — conflict check names `--note`).
- `wiki create`, `wiki update`: add `--content-file`. Helper returns raw
  markdown; the existing `[]byte(content)` → base64 step is unchanged.
- Tests: unit + integration (release notes from file; wiki page from file).

### W4 — Tier 2 comments (`--comment-file`)

- `issue close`, `issue reopen`, `pr close`, `pr merge`: add `--comment-file`.
  (`pr merge` also has `--commit-message` — out of scope, untouched.)
- Tests: unit + integration (close with `--comment-file -`).

### W5 — Docs + closeout

- Update help text / usage consistency across the 15 flags.
- Refresh `docs/agents/issue-tracker.md` only if it enumerates these flags
  (it currently does not list per-command flags — likely no change).
- Run the full gate; close #135.

## Verification gate

- `just check` (lint + vet + unit) green.
- `just test-integration` green against a fresh ephemeral Forgejo.
- Every new companion flag has a unit test + at least one integration test
  covering the **file** and the **stdin (`-`)** paths, plus the **conflict**
  error.

## Risks / notes

- No interface change → no mock regeneration.
- Wiki content is base64-encoded on send; helper stays raw, encoding unchanged.
- Empty file resolves to `""` — valid for optional bodies; must not be mistaken
  for "unset" in conflict logic (conflict uses `IsSet`, not non-empty).
- `-` with a non-piped stdin must fail fast (clear error), never block.
