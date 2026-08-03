---
status: proposed
date: 2026-08-03
tags: [actions, plan]
related: [#58, "#42", "#47", "#119", ADR-0010, ADR-0011]
---

# Plan 0001 — Implement the Forgejo v16 Actions capabilities (unblocked)

## What changed (why this is possible now)

Two gates that parked most of the Actions surface have fallen:

1. **SDK bump.** `go.mod` now `replace`s the fork to
   `github.com/denkhaus/forgejo-sdk/forgejo/v2 v2.4.1-forgejo-16.0.2`
   (commit `24a39c5`). The fork now ships the v16 Actions client surface we
   previously had to fake with raw HTTP — see [§ New SDK surface](#new-sdk-surface-v241-forgejo-1602).
2. **Instance upgrade.** The live instance `git.cluster.mirtuell.net` is now on
   **Forgejo v16** (confirmed by the operator, 2026-08-03). The version-gated
   routes (logs / jobs / artifacts / cancel) are therefore reachable at runtime,
   not just present in the SDK types. The historical forgejo-helm-chart blocker
   (recorded 2026-07-23) is resolved.

`go vet` + `go test -short ./...` are green against the new tag. The one breaking
SDK change — `CheckMyQuota()` → `CheckMyQuota(subject string)` — is unused by the
CLI, so no code change was required.

> **Methodology note (ADR 0011).** The instance-version claim is operator-confirmed.
> Per ADR 0011, the first implementation step of each wave is a **live probe** of
> the route against `git.cluster.mirtuell.net` (now v16) before building on it —
> the same discriminator (plain-text `404 page not found` = unregistered) used in
> `docs/research/forgejo-actions-api-matrix.md`.

## Scope

### Now unblocked — implement (version-gated, v16 ✓)

| # | Capability | SDK method (v2.4.1) | CLI command | Resolves |
|---|---|---|---|---|
| 1 | Cancel a run | `CancelActionRun(owner,repo,runID)` | `actions runs cancel <run-number>` | #47/#58 (cancel part) |
| 2 | Delete a run | `DeleteActionRun(owner,repo,runID)` | `actions runs delete <run-number>` | run-lifecycle |
| 3 | List a run's jobs | `ListActionRunJobs(owner,repo,runID)` | `actions runs jobs <run-number>` (new subgroup) | #51 |
| 4 | Run-level logs (ZIP) | `GetActionRunLogs(owner,repo,runID) (io.ReadCloser,…)` | `actions runs logs <run-number>` | #43/#49/#58 logs |
| 5 | Job-level logs (text) | `GetActionJobLogs(owner,repo,jobID,opt) (io.ReadCloser,…)` | `actions runs logs <run-number> --job <id>` | #49 per-job |
| 6 | List artifacts (repo) | `ListActionArtifacts(owner,repo,opt)` | `actions artifacts list` (new subgroup) | #58 artifacts |
| 6b | List artifacts (by run) | `ListActionRunArtifacts(owner,repo,runID,opt)` | `actions runs artifacts <run-number>` | #58 artifacts |
| 7 | Get one artifact | `GetActionArtifact(owner,repo,artifactID)` | `actions artifacts view <id>` | #58 |
| 8 | Download artifact (zip) | `DownloadActionArtifact(owner,repo,artifactID) (io.ReadCloser,…)` | `actions artifacts download <id>` | #58 |
| 9 | Delete artifact | `DeleteActionArtifact(owner,repo,artifactID)` | `actions artifacts delete <id>` | #58 |

New models now in the SDK: `ActionArtifact`, `ActionRunJob` (already used by
`SearchOrgRunnerJobs`). New option types: `ListActionArtifactsOption`,
`GetActionJobLogsOption`.

### Still parked — do NOT implement

These are **Forgejo fork divergences** (absent in *all* Forgejo versions, not a
version gate). The v16 upgrade does **not** help them. Rerun stays under
[ADR 0010](../adr/0010-actions-rerun-parked-upstream-blocked.md).

| Capability | Why | Tracker |
|---|---|---|
| Rerun run / rerun job | Gitea-only; plain-404 even on v16 | #119 (blocked, ADR 0010) |
| Org / user run listing | Admin-scope only in Forgejo | #47 (drop or reframe to admin) |
| Workflows listing/management | Gitea-only | — |
| Approve a run | No API anywhere (UI-only) | — |

## New SDK surface (v2.4.1-forgejo-16.0.2)

Exact signatures (verified by checking out tag `forgejo/v2.4.1-forgejo-16.0.2`
in the SDK fork at `../forgejo-sdk` — the same tag `go.mod` resolves via its
`replace` directive — then grepping `forgejo/*.go`. To re-verify before Wave 1:
`git -C ../forgejo-sdk checkout forgejo/v2.4.1-forgejo-16.0.2 && grep -rnE 'func \(c \*Client\) (CancelActionRun|GetActionRunLogs|…)' forgejo/*.go`):

```go
// forgejo/repo_action_run.go
func (c *Client) DeleteActionRun(owner, repo string, runID int64) (*Response, error)
func (c *Client) CancelActionRun(owner, repo string, runID int64) (*Response, error)
func (c *Client) ListActionRunJobs(owner, repo string, runID int64) ([]*models.ActionRunJob, *Response, error)
func (c *Client) GetActionRunLogs(owner, repo string, runID int64) (io.ReadCloser, *Response, error)
func (c *Client) GetActionJobLogs(owner, repo string, jobID int64, opt GetActionJobLogsOption) (io.ReadCloser, *Response, error)
type GetActionJobLogsOption struct{ … } // incl. Attempt

// forgejo/repo_action_artifact.go
type ListActionArtifactsOption struct{ … } // ListOptions-shaped
func (c *Client) ListActionArtifacts(owner, repo string, opt ListActionArtifactsOption) ([]*models.ActionArtifact, *Response, error)
func (c *Client) ListActionRunArtifacts(owner, repo string, runID int64, opt ListActionArtifactsOption) ([]*models.ActionArtifact, *Response, error)
func (c *Client) GetActionArtifact(owner, repo string, artifactID int64) (*models.ActionArtifact, *Response, error)
func (c *Client) DownloadActionArtifact(owner, repo string, artifactID int64) (io.ReadCloser, *Response, error) // SDK follows the 302
func (c *Client) DeleteActionArtifact(owner, repo string, artifactID int64) (*Response, error)

// forgejo/user_quota.go  (breaking; unused by CLI — no action)
func (c *Client) CheckMyQuota(subject string) (bool, *Response, error)
```

> Note: `GetActionsRun()` (no args) also exists — it hits the token-scoped
> `/actions/run` route, not a repo-scoped fetch. **Out of scope** for this plan;
> the repo-scoped `GetActionRun(owner,repo,runID)` already covers `runs view`.

## Cross-cutting concerns (apply to every wave)

1. **Run-number → internal id resolution (the #76 pattern).** Every run-scoped
   SDK method above takes the **internal DB `runID`**, but the CLI surface is the
   **run-number** (`ActionRun.Index`, the `#` from `runs list`). `doViewActionRun`
   (`commands/actions/runs.go:137`) already shows the canonical resolution:
   `ListActionRuns{RunNumber: N}` → `runs[0].ID`. Extract this into a shared
   helper (e.g. `shared.ResolveRunID(svc, owner, repo, runNumber) (int64, error)`)
   and reuse it in `cancel`, `delete`, `logs`, `jobs`, `runs artifacts`. Job-level
   `logs` takes `jobID` directly (resolve from `runs jobs` output).
2. **Streaming readers bypass OutputService.** `GetActionRunLogs`,
   `GetActionJobLogs`, `DownloadActionArtifact` return `io.ReadCloser`. Raw bytes
   go straight to stdout/file via `io.Copy`; the caller closes the reader. The
   existing `io.Reader` precedent is `CreateReleaseAttachment` (upload); download
   is the inverse. Run-level logs are a **ZIP** (`application/zip`); iterate with
   `archive/zip` and concatenate per-job entries. See the response-shape spec in
   `docs/research/forgejo-actions-api-matrix.md` (`.MISSING`/`.PARTIAL` markers,
   200-with-only-markers = in-progress, 404 = run absent).
3. **Output formatters + field-key constants (ADR 0002 / mx-c7b1c3).** New
   format-aware formatters are needed for `ActionRunJob` and `ActionArtifact`.
   Extract their field keys as `Field*` constants in `internal/output/fields.go`
   **and apply them to sibling action formatters** — a new formatter trips goconst
   once shared literals cross the 3-occurrence threshold. Add `PrintActionRunJobs`,
   `PrintActionArtifacts` to `OutputService` (`internal/output/service.go`), wire
   in the registry, regenerate mocks (`just mocks`).
4. **Graceful degradation (#67 pattern).** If a v16 route 404s on an older
   instance, surface a clear "needs Forgejo ≥ 16" hint rather than a raw 404. The
   matrix doc's plain-404 discriminator lets the CLI detect "route unregistered"
   vs "resource missing."
5. **Constants.** Add command-name constants (`Cancel`, `Delete`, `Logs`, `Jobs`,
   `Artifacts`, …) to `internal/constants/commands.go`; register new subcommands
   in `commands/actions/actions.go`.
6. **Testing.** Unit (`do*` extraction + gomock stubs, including a canned ZIP
   `io.ReadCloser` for logs). Integration (`//go:build integration`, ephemeral v16
   via `just forgejo-test`) — **now viable** because the instance + the compose
   harness are v16. Add a live smoke step against `git.cluster.mirtuell.net`.

## Implementation waves (ordered; each is a shippable PR)

Every wave follows the **service-interface-first loop**: add `ForgejoService`
method (`internal/shared/interface.go`) → implement on `forgejoImpl`
(`internal/forgejo/service.go`) → `just mocks` → command(s) in
`commands/actions/` → tests.

### Wave 1 — Run lifecycle: cancel + delete (smallest, no streaming, no new model)
- Interface: `CancelActionRun`, `DeleteActionRun` (both `(owner,repo,runID) error`).
- Command: extend `runsCmd()` with `runCancelCmd()`, `runDeleteCmd()`. Take
  `<run-number>`, resolve via the shared `ResolveRunID` helper.
- Confirmations: destructive ops — `delete` should require confirmation unless a
  `--yes`/`-y` flag is passed (match existing destructive-command convention;
  check `repo delete` / `pr merge`).
- Live-probe check (ADR 0011): `POST …/runs/{id}/cancel`, `DELETE …/runs/{id}`.

### Wave 2 — Jobs: `runs jobs <run-number>` (unblocks logs `--job`)
- Interface: `ListActionRunJobs(owner,repo,runID) ([]*models.ActionRunJob, error)`.
- New subgroup `jobsCmd()` under `runs` (or a `runJobsCmd()` subcommand). Reuse
  `ResolveRunID`.
- Output: new `PrintActionRunJobs` formatter + `Field*` constants (conclusion,
  status, duration, runner, started, job-id, name, attempt). `ActionRunJob` is
  richer than the matrix's "sparse" note — verify fields live.
- This is the prerequisite for `logs --job <id>`: the job list gives the `jobID`
  and `attempt` that `GetActionJobLogs` needs.

### Wave 3 — Logs: run-level (ZIP) + job-level (text)  ← the big one
- Interface: `GetActionRunLogs(owner,repo,runID) (io.ReadCloser, error)`,
  `GetActionJobLogs(owner,repo,jobID,attempt) (io.ReadCloser, error)`.
- Command `actions runs logs <run-number>` per the prototype
  (`docs/prototype/actions-runs-logs.md`), **now using the SDK method instead of
  CLI-side raw HTTP** (the prototype's "CLI-owned raw GET" architecture is
  superseded — the SDK ships the reader). Default = print concatenated per-job
  logs; `--save [<path>]` = write the ZIP; `--job <id> [--attempt N]` = one job
  via the job-level endpoint; client-side `--grep`/`--tail`/`--since` filters on
  the fetched text.
- ZIP handling: `archive/zip` iterate; surface `.MISSING`/`.PARTIAL` markers; 200
  with only markers = "no logs yet" (exit 0, not silent); 404 = run absent.
- See the prototype for the resolved open decision (print default) and edge cases.

### Wave 4 — Artifacts: list / view / download / delete
- Interface: `ListActionArtifacts`, `ListActionRunArtifacts`, `GetActionArtifact`,
  `DownloadActionArtifact` (→ `io.ReadCloser`), `DeleteActionArtifact`.
- New subgroup `artifactsCmd()` under `actions`: `list`, `view <id>`,
  `download <id> [--out <path>]`, `delete <id>`. Plus `runs artifacts
  <run-number>` for the run-scoped list.
- Output: new `PrintActionArtifacts` formatter + `Field*` constants (id, name,
  size, expired, created, updated, download-url).
- Download streams to stdout/file (`io.Copy`); SDK follows the 302. `delete` =
  destructive → confirm/`--yes`.

## Verification / acceptance (each wave)

- `just check-fast` (vet + gofmt), `just lint`, `just test-unit` green.
- `just mocks` re-run after every `interface.go` / `service.go` (OutputService) change.
- Integration: `just forgejo-test` against ephemeral v16; add a case per wave.
- Live smoke: one manual run per command against `git.cluster.mirtuell.net` (v16).

## Documentation updates done alongside this plan (this branch)

Status banners added (instance now v16 + SDK bumped) — historical probe results
left intact as the 15.0.3 record:

- `docs/research/2026-07-23-actions-api-capabilities.md` — unblock banner.
- `docs/research/forgejo-actions-api-matrix.md` — unblock banner.
- `docs/research/forgejo-run-lifecycle-artifacts-api.md` — unblock banner.
- `docs/research/sdk-actions-runner-audit.md` — "SDK now exposes these" note.
- `docs/prototype/actions-runs-logs.md` — "now unblocked; use SDK method" note.
- [ADR 0010](../adr/0010-actions-rerun-parked-upstream-blocked.md) — update note
  (siblings unlocked by v16; **rerun stays parked**).

## Recommended tracker actions (operator-driven, not auto-created)

- Reopen / graduate #58 into per-wave issues (cancel/delete, jobs, logs,
  artifacts), or file one issue per wave referencing this plan.
- Keep #119 `blocked` (rerun) — unchanged.
- Consider an `admin actions runs|jobs list` issue (admin-scope listing is the
  only cross-scope path in Forgejo; swagger-derived, **untested** — probe first
  per ADR 0011).

## Out of scope / future

- Rerun (#119) — parked until Forgejo ports the route (ADR 0010).
- `GetActionsRun()` token-scoped endpoint — curiosity, not needed.
- Admin-scope run/job listing — needs a live probe before building.
- Workflows listing/management — Gitea-only.
