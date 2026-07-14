# Prototype: output model for `actions runs` & `actions jobs`

Part of wayfinder map **#42**; decision ticket **#44**.
Follows the existing list/view output conventions: `IssueListItem`/`PRListItem`
in `internal/shared/responses.go`, `XFieldNames`+`FilterXFields` in
`internal/output/fields.go`, format-aware `PrintX*` on `OutputService`,
`applyOutput`, and `shared.PaginateAll` for `--all`.

## Model constraints (from the SDK)

- **`ActionRun` is rich:** `ID`, `Index` (run number, json `index_in_repo`),
  `Title`, `Status`, `Event`, `TriggerEvent`, `WorkflowID`, `CommitSHA`,
  `PrettyRef` (json `prettyref` — branch/ref display), `Created`/`Started`/
  `Stopped`/`Updated` (`strfmt.DateTime`), `Duration`, `TriggerUser` (`*User`),
  `HTMLURL`, `NeedApproval`/`IsForkPullRequest`.
- **`ActionRunJob` is sparse in this SDK version:** `ID`, `Name`, `Status`,
  `Attempt`, `RunsOn` (labels), `Needs`, `TaskID`, `Handle`. **No
  conclusion / duration / runner fields.** Richer job info needs an SDK model
  extension (separate from #58 wave-1). Wave-1 ships the sparse job view.
- `ListActionRunsOption`: `ListOptions` + `Events []string`, `Status []string`,
  `RunNumber int64`, `HeadSHA string` → the list filters.
- `ListActionRunResponse{Entries []*ActionRun, TotalCount}`; the SDK
  `ListActionRuns` returns `[]*ActionRun` (TotalCount discarded — note if a
  total is wanted later).
- `Status` vocabulary (from the option comment): `unknown, waiting, running,
  success, failure, cancelled, skipped, blocked`.

## Commands & shapes (proposed)

### `actions runs list`
- New `shared.ActionRunListItem`: `num` (Index), `title`, `workflow`, `event`,
  `ref` (PrettyRef), `status`, `duration`, `trigger` (TriggerUser.UserName),
  `when` (Started), `commit` (CommitSHA), `url` (HTMLURL).
- `output.ActionRunFieldNames` + `FilterActionRuns` + `PrintActionRuns`
  (format-aware: table/plain/csv/markdown/yaml/json/minimal).
  Default `--fields`: **decided below**.
- Flags mirror `issue list`: `--repo --all --output --fields --limit --page`
  + run filters `--event --status --head-sha --run-number`.

### `actions runs view <id>`
- `shared.ActionRunViewResponse` (mirrors `IssueViewResponse`): run fields +
  nested `jobs []ActionRunJobListItem`.
- `PrintActionRunView`: run header (title, status, event, ref, commit,
  trigger, duration, timing, url) then a jobs table.

### `actions jobs list <run-id>`
- `shared.ActionRunJobListItem`: `id`, `name`, `status`, `attempt`,
  `runs-on` (joined), `needs` (joined).
- `ActionRunJobFieldNames` + `FilterActionRunJobs` + `PrintActionRunJobs`.
  Default fields: `name, status, attempt, runs-on`.

## Loop

Add list-item structs + mappers (`internal/shared/responses.go`) → field maps
+ filters (`internal/output/fields.go`) → `PrintActionRuns` /
`PrintActionRunJobs` / `PrintActionRunView` on `OutputService` + impl
(`internal/output/service.go`) → **`just mocks`** (OutputService changed) →
commands (`commands/actions/runs.go`, `jobs.go`) → unit + integration tests.

## Open decision

Default `--fields` for `actions runs list` (table/plain): **compact / minimal /
verbose** — see the posed question. `--fields` always allows custom sets
afterwards, so this only fixes the no-flags default.
