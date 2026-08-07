# #141 — `release update`: ResolveContent guard + `updateAction` flag→opts test

Follow-up to PR #140 (`release update` preserves existing notes, fixes #138). #140 merged
without the two non-blocking 🟢 items from review #519 (*"only optional polish remains"*).
This plan closes #141.

Refs: #138, #140. Review run #519.

## Deliverable 1 — guard `ResolveContent` behind the note flag (`commands/release/update.go`)

**Problem (🟢 2).** `ResolveContent` is called unconditionally at `update.go:60` even when
neither `--note` nor `--note-file` is set. The mirrored code in `issue/update.go:55-61` already
guards it behind `IsSet("body") || IsSet("body-file")`. PR #140 cited the issue-update guard as
the "established pattern" — release should match.

It is **behavior-neutral**: when no note flag is set, `resolveContent` returns `("", nil)`, and
`noteOption(false, "") == nil` already. So existing tests stay green; this is stylistic parity,
not a bug fix.

**Change.** Move `ResolveContent` inside an `IsSet` branch; compute `noteSet` once and reuse it
(eliminating the double `IsSet` on the current line 80):

```go
opts := forgejo_sdk.EditReleaseOption{}
if cmd.IsSet(Tag) {
    opts.TagName = cmd.String(Tag)
}
if cmd.IsSet(output.FieldTitle) {
    opts.Title = cmd.String(output.FieldTitle)
}
if cmd.IsSet(output.FieldTarget) {
    opts.Target = cmd.String(output.FieldTarget)
}
// Resolve note content only when a note flag is set, matching issue update
// (commands/issue/update.go). When neither is set, Note stays nil → existing
// notes are preserved via omitempty (forgejo-cli #138).
noteSet := cmd.IsSet(Note) || cmd.IsSet(NoteFile)
var note string
if noteSet {
    n, err := shared.ResolveContent(cmd, Note, NoteFile)
    if err != nil {
        return cli.Exit(err.Error(), 1)
    }
    note = n
}
opts.Note = noteOption(noteSet, note)
```

## Deliverable 2 — `TestUpdateAction` (`commands/release/update_test.go`)

**Problem (🟢 1).** `updateAction`'s flag→opts wiring is untested at the command level. The
`IsSet` gates for `TagName`/`Title`/`Target`, the `*bool` draft/prerelease gates, and the
`--body`→`--note` alias (`--body` must set `IsSet("note")`) are all unasserted. Existing tests
cover only `performUpdateRelease` (pre-built opts) and `noteOption` (unit).

### Decision: test style A — action-level via the `di.WithInjector` test hatch

`internal/di/container.go:77` ships `WithInjector` explicitly as *"a test-only escape hatch
that lets action-level tests run against a fresh, mock-backed injector"* — built for exactly
this. It drives the **real** `updateAction` through flag parsing + DI and asserts on the
captured `EditReleaseOption`. Rejected alternatives:

- **B (extract `buildEditOptions`, unit-test it):** clean, but scope creep beyond the two 🟢
  items — a refactor + its tests, when one test through the real action covers the same wiring.
- **C (integration test):** docker-bound, and crucially **cannot assert `opts`** — only the
  server-side read-back. The whole point of 🟢 1 is asserting the flag→opts mapping, so
  integration under-tests it.

### Harness (per case)

```go
inj := do.New()
do.Provide(inj, func(do.Injector) (shared.ForgejoService, error) { return mockSvc, nil })
do.Provide(inj, func(do.Injector) (output.OutputService, error) { return mockOutput, nil })
ctx := di.WithInjector(context.Background(), inj)

mockSvc.EXPECT().UpdateRelease("owner", "repo", int64(1), gomock.Any()).
    DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.EditReleaseOption) (*models.Release, error) {
        tt.assert(t, opts)
        return defaultRelease(1, "v1.0.0"), nil
    })
mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

runArgs := append([]string{"update", "1", "--repo", "owner/repo"}, tt.args...)
require.NoError(t, UpdateCmd().Run(ctx, runArgs))
```

- Arg `"1"` parses via `shared.ParseIndex` → numeric ID → only `UpdateRelease` is expected
  (no `GetReleaseByTag`). Reuses the `DoAndReturn` opts-capture technique already in
  `TestPerformUpdateRelease` (update_test.go:25-30) and the `defaultRelease` helper.
- The assertion runs **inside** the mock callback — the same pattern the existing tests use.

### Cases

| # | args (after `update 1 --repo owner/repo`) | asserts |
|---|---|---|
| 1 | `--note x` | `Note != nil && *Note == "x"`; `Title/TagName/Target == ""`; `IsDraft/IsPrerelease == nil` |
| 2 | `--body x` | identical to #1 — proves `--body` sets `IsSet("note")` (the exact wiring #519 flagged) |
| 3 | `--note ""` | `Note != nil && *Note == ""` (deliberate clear, #138 contract) |
| 4 | `--title T` | `Note == nil` (notes preserved; exercises Deliverable-1 path where `ResolveContent` is skipped) and `Title == "T"` |
| 5 | `--title T --tag v2 --target main --draft --prerelease` | all gates populate: `Title/TagName/Target` set, `IsDraft/IsPrerelease` non-nil `*bool == true` |

New imports in `update_test.go`: `context`, `github.com/samber/do/v2`,
`internal/di`, `internal/shared`, `internal/output`. (`mocks`, `gomock`, `require`,
`forgejo_sdk`, `models` already imported.)

## Reuse — not re-created
- `noteOption` (update.go:119) — unchanged, already unit-tested (`TestNoteOption`).
- `di.WithInjector` / `GetOrCreateInjector` (container.go:77/83) — the test hatch; no new DI infra.
- `mocks.MockForgejoService.UpdateRelease` (mock_forgejo_service.go:2273) — existing mock.
- **No** `ForgejoService`/`OutputService` interface change → **`just mocks` NOT needed.**

## Verification
- `go test ./commands/release/ -run TestUpdateAction -v` — new test green.
- `go test -short ./commands/release/` — package green (confirms Deliverable 1 is behavior-neutral).
- `just check-fast` — `go vet` + gofmt over the two changed files.
- `just test-unit` — whole-suite gate.

## Out of scope
- No integration test (decision A over C). No `buildEditOptions` extraction (decision A over B).
- SDK `EditReleaseOption` struct-tag verification (the 🟡 from review #519) is already resolved
  by the `IsSet` gating landed in #140 — not re-opened.
