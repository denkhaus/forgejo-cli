# Forgejo Actions Run Logs API — research

Source of truth: Forgejo source (`forgejo` branch on codeberg.org/forgejo/forgejo),
cross-checked against Gitea `main` and the published Gitea API spec (docs.gitea.com/api/next).
Researched 2026-07-14. **Not committed** — design input only.

> HEADLINE: Forgejo ships a **run-level** logs endpoint that Gitea does not have.
> Gitea `main` exposes only a **job-level** logs endpoint. Forgejo rewrote both and
> added the run-level ZIP. This is a Forgejo-specific extension — do not assume a
> Gitea server has `runs/{run_id}/logs`.

---

## 1. Endpoints

### Run-level logs (FORGEJO-ONLY)

```
GET /api/v1/repos/{owner}/{repo}/actions/runs/{run_id}/logs
```

- Handler: `GetActionRunLogs` in `routers/api/v1/repo/action.go`
- Route registration: `routers/api/v1/api.go` line ~906
  `m.Get("/{run_id}/logs", repo.GetActionRunLogs)`
- **Does NOT exist on Gitea `main`.** Gitea has no run-level logs route.

### Job-level logs (both Gitea and Forgejo)

```
GET /api/v1/repos/{owner}/{repo}/actions/jobs/{job_id}/logs
```

- Forgejo handler: `GetActionJobLogs` (same file as above).
- Gitea handler: `DownloadActionsRunJobLogs` (different implementation, different
  swagger response shape — "output blob content" vs Forgejo's `text/plain`).
- Route (Forgejo `api.go` ~899): `m.Get("/jobs/{job_id}/logs", repo.GetActionJobLogs)`

Both endpoints are **GET**, confirmed by swagger annotations and route registration.

---

## 2. Response — Content-Type and body

### Run-level (`runs/{run_id}/logs`) → ZIP archive

```
Content-Type:        application/zip
Content-Disposition: attachment; filename="run-{run_id}-logs.zip"
```

Body is a binary ZIP stream. The handler calls
`actions_service.WriteRunLogsZip(ctx, ctx.Resp, run)` and streams directly to the
response writer (no Content-Length — it is streamed).

### Job-level (`jobs/{job_id}/logs`) → plaintext

```
Content-Type:  text/plain; charset=utf-8     (Forgejo pins this explicitly)
Accept-Ranges: bytes                          (http.ServeContent → Range support)
```

- 200 full body, or **206 Partial Content** for `Range:` requests.
- Download filename (Content-Disposition not force-set; `http.ServeContent` uses it
  internally): `job-{job_id}-attempt-{N}.log`.
- Gitea's equivalent returns "output blob content" (less well-specified).

---

## 3. ZIP internal structure (run-level)

Authoritative source: `WriteRunLogsZip` in `services/actions/job_logs.go`.

**One entry per job** in the run (the latest/current attempt of each job).

### Entry filename convention

```
{job-name}-{job-id}-attempt-{N}.log
```

- `job-name` — sanitized: control bytes (`<0x20`, `0x7f`), `/`, and `\` are stripped;
  UTF-8 passes through; empty after sanitizing becomes literal `job`.
- `job-id` — numeric job ID (prevents collisions when two jobs share a name).
- `N` — the job's **current attempt number** (`job.Attempt`). The run itself has no
  attempt number; jobs are re-run independently, so different jobs in the same ZIP
  can show different attempt numbers.

Examples: `build-42-attempt-1.log`, `test (matrix)-57-attempt-2.log`.

### Marker entries (no separate manifest)

There is **no metadata/JSON manifest entry**. Per-job problems are encoded inline as
**marker entries** — same `{name}-{id}-attempt-{N}` prefix, but a different extension
and a short human-readable body:

| Condition                                   | Extension  | Body example                                  |
|---------------------------------------------|------------|-----------------------------------------------|
| Job not executed yet (`TaskID == 0`)        | `.MISSING` | `job has not been executed yet\n`             |
| Task lookup failed                          | `.MISSING` | `task lookup failed: <err>\n`                 |
| Logs expired (`task.LogExpired`)            | `.MISSING` | `logs have been cleaned up\n`                 |
| Log storage open failed                     | `.MISSING` | `log open failed: <err>\n`                    |
| Zip entry create failed                     | `.MISSING` | `zip entry create failed: <err>\n`            |
| Log read failed mid-stream (`io.Copy`)      | `.PARTIAL` | `log read failed mid-stream: <err>\n`         |

So **the ZIP is always well-formed** even when some jobs have no logs — every job is
represented by either a `.log` entry (real content) or a `.MISSING`/`.PARTIAL` marker.

---

## 4. Status codes

### Run-level (`runs/{run_id}/logs`)

| Code | When                                                                 |
|------|----------------------------------------------------------------------|
| 200  | Run found and belongs to repo. ZIP streamed (marker entries encode per-job failures). |
| 401  | Not authenticated.                                                   |
| 403  | Authenticated but lacking permission.                                |
| 404  | Run ID does not exist, OR run exists but belongs to a different repo (`run.RepoID` mismatch). |
| 500  | `WriteRunLogsZip` hard-failed (e.g. could not load jobs). Headers already sent → client sees truncated ZIP. |

**Crucial behavior:** a run that is still in-progress or whose jobs have produced no
logs yet does **NOT** 404 and does **NOT** return an empty body. It returns **200**
with a valid ZIP whose entries are `.MISSING` markers ("job has not been executed yet").
404 means only "the run itself doesn't exist (in this repo)."

### Job-level (`jobs/{job_id}/logs`)

| Code | When                                                                        |
|------|-----------------------------------------------------------------------------|
| 200  | Log available (full body).                                                  |
| 206  | Range request satisfied (partial body).                                      |
| 401  | Not authenticated.                                                          |
| 403  | Lacking permission.                                                         |
| 404  | Job not found / wrong repo / **job not executed yet** / **logs expired**.   |

At the job level the sentinel errors `ErrNotExist`, `ErrJobNotExecuted`, and
`ErrLogsExpired` ALL collapse to **404** (unlike the run-level ZIP, which represents
the same conditions as `.MISSING` entries inside a 200).

---

## 5. Authentication

Same auth as the rest of the API. Swagger authorizations for both endpoints:

`BasicAuth`, `Token`, `AccessToken`, `AuthorizationHeaderToken`, `SudoParam`,
`SudoHeader`, `TOTPHeader`

In practice: a **Bearer token** via the `Authorization` header (the CLI's existing
`AuthorizationHeaderToken` path) works, identical to every other authenticated call.

---

## 6. Query parameters

- Run-level: **none** (path params only: `owner`, `repo`, `run_id`).
- Job-level: optional `?attempt=N`
  - 1-based attempt number matching the `attempt` field from the job-listing endpoints.
  - Omit to get the latest attempt. Selects a historical attempt via
    `GetTaskByJobAttempt`. (Forgejo only; not present on Gitea's handler.)

---

## 7. SDK status (local forgejo-sdk)

The local forgejo-sdk (`/home/denkhaus/dev/gomodules/forgejo-sdk`) has **no method**
for either logs endpoint — grep for `logs`, `RunLog`, `GetRunLog`, `/logs`,
`DownloadLogs` returns nothing in the action-related files. A new SDK client method
(for the raw `io.Reader` ZIP body, and/or the plaintext job log) will be needed before
or alongside the CLI command.

---

## 8. CLI design implications

For `forgejo actions runs logs <run-id>`:

- **Default: download the ZIP to a file** (`run-<id>-logs.zip` or `-o <path>`).
  This mirrors the API's native shape (Content-Disposition is an attachment) and
  preserves per-job granularity + marker entries. Lowest surprise.
- **`--job <job-id>` (`--attempt N`):** hit the job-level endpoint instead and print
  plaintext to stdout (streamable, supports `--follow`-style tailing via Range later).
  This is the "show me one job's log now" path.
- **`--print` / `--extract`:** after downloading the ZIP, extract and concatenate all
  `.log` entries to stdout (skip/surface `.MISSING`/`.PARTIAL` markers). Useful for
  piping to `grep`/`less`. A `--job <name-or-id>` filter against the ZIP's entry names
  is a natural extension.
- **Never assume a 404 means "still running."** At run level, in-progress runs return
  200 + `.MISSING` entries; 404 strictly means "no such run." Surface marker entry
  bodies to the user so "job has not been executed yet" is visible rather than silent.
- **Gitea compatibility:** the run-level endpoint is Forgejo-only. If Gitea support
  matters, fall back to: list run jobs (`runs/{run}/jobs`) → loop the job-level
  endpoint → build the ZIP client-side. Detect via 404 on the run-level call.

---

## 9. Key source references (Forgejo `forgejo` branch)

| File | Symbol | Purpose |
|------|--------|---------|
| `routers/api/v1/repo/action.go` | `GetActionRunLogs` | Run-level handler; sets `application/zip`, streams ZIP. |
| `routers/api/v1/repo/action.go` | `GetActionJobLogs` | Job-level handler; `text/plain`, Range via `http.ServeContent`. |
| `routers/api/v1/api.go` ~899,~906 | route registration | `jobs/{job_id}/logs`, `runs/{run_id}/logs`. |
| `services/actions/job_logs.go` | `WriteRunLogsZip` | Builds the ZIP: per-job `.log` entries + `.MISSING`/`.PARTIAL` markers. |
| `services/actions/job_logs.go` | `OpenJobLogReader` | Resolves job→task→log reader; `?attempt` handling; `ErrJobNotExecuted`/`ErrLogsExpired`. |
