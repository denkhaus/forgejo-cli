# Plan: Keep goconst, extract constants (ADR 0002 + chunked refactor)

**Date:** 2026-07-19
**Tracking:** #63 (CI-parity audit — "make `just lint` green" half)
**Status:** Proposed
**Site catalog:** `docs/plans/2026-07-19-goconst-constants-refactor-catalog.md` — exhaustive, exact `file:line` for all **442 goconst-reported sites (166 unique strings)**, grouped A–E (ArgsUsage / output field keys+headers / cross-package / per-package / test fixtures) with proposed const name, home, scope, and action per string, plus a per-file checklist (Section F). This is the authoritative edit list — **no re-research needed**. Regenerate via the catalog generator (was `scripts/gen_goconst_catalog.py`; removed when `scripts/` went Nushell-only in #104, recoverable at commit `9bd0615`).

## Context

The #63 CI-parity audit found `just lint` (`golangci-lint run`) is red: goconst flags **166 unique strings across 442 sites** (golangci-lint's 50/run cap is what made it look like "200"). This was masked by CI's separate 3 s infra failures, so goconst has effectively been off-enforcement and the codebase accumulated hardcoded strings — including JSON field keys that the maintainers already marked with `//nolint:goconst` in `internal/output/`, signalling known-wanted deduplication.

Decision (2026-07-19): **keep goconst** and fix it properly by extracting real constants — *not* disable, tune, or blanket-exclude. Tests must reuse production constants; arbitrary test fixtures get test-local named constants; `//nolint:goconst` only for rare genuine one-offs. The decision is recorded in **ADR 0002**.

**Outcome:** `just lint` green; existing `//nolint:goconst` markers in `internal/output/` retired by real dedup; constants centralized per the established `internal/constants/` precedent.

**Exploration basis:** three read-only surveys — ADR format + constants precedents; goconst category map (counts, intra- vs cross-package); test string-reference patterns.

## Deliverable 0 — ADR 0002

- **File:** `docs/adr/0002-keep-goconst-extract-constants.md`, modeled exactly on `docs/adr/0001-user-action-secrets-hidden.md` — one-sentence H1; unheaded Context+Decision paragraph; `## Considered` (bold option names, one `(chosen)`); `## Revert` (trigger condition); tracker refs as `#NN`.
- **Considered:** Disable goconst (loses enforcement) · Tune `min-occurrences` (borderline noise; doesn't fix the fixture bulk) · Blanket `_test.go` exclusion (loses test enforcement — contradicts the reuse goal) · **Extract constants + test-local fixtures (chosen)**.
- **Scope boundary stated:** does *not* fix the CI runner (#63's infra half) — separate.

## Constant-placement policy (three homes, matching precedent)

1. **`internal/constants/`** (cross-cutting) — extend the existing `state.go` pattern (`StateOpen`/`StateClosed`); complete its adoption where `"open"`/`"closed"` literals remain. Add cross-package enums used by ≥3 packages: output-format + color values (reuse `internal/output`'s `type Format`). Adopt in `internal/shared/repo.go` (`OutputFlag`) + tests.
2. **`internal/output/fields.go`** (output domain) — extract the ~52 field-key/column strings into a `const` block: the `IssueFieldNames`/`PRFieldNames` map keys, `*DefaultCols` headers (`print_types.go`), the `case "title"/"state"` selectors in `service.go` + `action_runs.go`, the map literals in `minimal.go`. **Retire the existing `//nolint:goconst` markers** by referencing these constants. `commands/<group>` rows that build `map[string]any{"num": ...}` import them.
3. **Per-package `commands/<group>/args.go`** (+ `flags.go` where warranted) — ArgsUsage placeholders (`<issue-number>`, `<org>`, `<pr-number>`, `<branch-name>`, …; 9 strings, 100 % prod, intra-package) and intra-package flag names. Plus `commands/pr/review_states.go` for the review switch enum (`approve`, `request-changes`, …).

## Test-fixture policy

- Tests referencing a **production identifier** (error message, enum, field key, flag name) → use the production constant.
- **Arbitrary fixture data** (`owner`, `alice`, `bug`, `ready-to-merge`, mock positional args) → **test-local named constants** at the top of each `*_test.go` (e.g. `const testOwner = "owner"`); cross-file fixtures share a small per-group test helper.
- `//nolint:goconst` reserved for rare genuine one-offs only. **No blanket `_test.go` exclusion** (would forfeit enforcement that tests reuse production constants).

## Chunked delivery

- **PR 1 — foundation:** ADR 0002 + constant infrastructure (`internal/constants/` adoption + cross-cutting enums; `internal/output/fields.go` field constants + retire existing nolint markers; prove the per-package `args.go` pattern on `commands/issue`). `just lint` still red (remaining packages) but the pattern is set and the largest cluster (output) is done.
- **PR 2 — `commands/issue`** (74 hits, biggest): ArgsUsage → `args.go`, flag names, adopt field constants, test fixtures.
- **PR 3 — `commands/pr`** (34): + `review_states.go` enum.
- **PR 4 — remaining groups** (release, repo, org, milestone, branch, wiki, user, block): repeating pattern.
- **PR 5 — `internal/shared` + cross-cutting enums + remaining test fixtures:** final mop-up → global `golangci-lint run` exit 0; comment on #63.

**Catalog → PR mapping:** Section B (24 output keys/headers) + Section C (4 cross-package idents) + ADR + structure → **PR 1**. Sections A (9 ArgsUsage), D (26 per-package), and E (103 test fixtures) are split across **PRs 2–5** by package — derive each PR's exact `file:line` scope from the catalog's Section F (per-file checklist) filtered by package (e.g. PR 2 = every row under `commands/issue/*`).

## Verification (each PR)

- `golangci-lint run --max-issues-per-linter 0 --max-same-issues 0` — site count drops (track the number).
- `go build ./...`, `go test -short ./...` (pure refactor — behavior unchanged, tests must stay green), `gofmt -l` empty.
- Final PR: `just check` (lint + vet + test) green locally.
- CI's 3 s infra failure is orthogonal — can't fully verify on the runner until that's fixed (separate issue).

## Non-goals

- CI runner / `runs-on: docker` fix and the golangci-lint CI setup step — the #63 infra half; recommend filing as a separate issue (on request).
