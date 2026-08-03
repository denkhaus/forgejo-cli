# Prototype: `forgejo actions runs logs`

> **🟢 STATUS UPDATE (2026-08-03) — UNBLOCKED + architecture superseded.** The
> instance is now **Forgejo v16** and the SDK is bumped to
> **v2.4.1-forgejo-16.0.2** (commit `24a39c5`), which now ships
> `Client.GetActionRunLogs(owner,repo,runID) (io.ReadCloser,…)` and
> `Client.GetActionJobLogs(...)`. So the prototype's step 2 ("CLI-owned raw GET")
> is **superseded** — implement `ForgejoService.GetActionRunLogs` as a thin wrapper
> over the SDK method (no CLI-side `*http.Client`). This is now the active
> Wave-3 deliverable; see [`docs/plans/0001-actions-v16-unblock.md`](../plans/0001-actions-v16-unblock.md).

> **⚠️ CORRECTION (2026-08-02):** This prototype assumed the run-logs endpoint works on Forgejo 15.0.3, but live probing returns plain-404 — the route is **not registered in Forgejo 15.0.3**. The endpoint is available in Forgejo 16.0+ only. See **`forgejo-actions-api-matrix.md`** for live-verified availability and **ADR 0011** for methodology.

Part of wayfinder map **#42**; decision ticket **#43**.
Grounded in `docs/research/forgejo-actions-api-matrix.md` (run-logs endpoint details) and the current CLI/SDK code.

## Update — post-discussion refinements

- **Default behavior: RESOLVED — print** concatenated per-job logs to stdout. `--save [<path>]` keeps the explicit ZIP-download mode.
- **Architecture: extend the forgejo-sdk, not CLI-side raw HTTP.** The CLI already `replace`s the SDK to the user's fork `github.com/denkhaus/forgejo-sdk` (go.mod), so we control it. Add `Client.GetActionRunLogs(owner,repo,runID)(io.ReadCloser,*Response,error)` to the SDK via its internal `getResponseReader`; the CLI's `ForgejoService.GetActionRunLogs` wraps it like any other method. Supersedes the "CLI-owned raw GET" below. Tracked in the SDK-extension ticket; #43 depends on it.
- **Filtering (added):** the run-logs endpoint returns the FULL per-job ZIP — no server-side time/limit/since params. The job-level endpoint supports HTTP `Range` (byte-range of one job). So the CLI applies **client-side filters** on the fetched text: `--since <time>` (Forgejo logs are timestamped per line), `--grep <regex>`, `--tail <n>`, `--job <id|name>`. These compose with the print default.

## The gap

The forgejo-sdk exposes **no** run-logs method. The Forgejo-native endpoint
`GET /api/v1/repos/{owner}/{repo}/actions/runs/{run_id}/logs` returns a streamed
**ZIP** (`Content-Type: application/zip`, `Content-Disposition: attachment; filename="run-{run_id}-logs.zip"`):
one entry per job named `{job-name}-{job-id}-attempt-{N}.log`, with inline
`.MISSING` (not executed / cleaned up) and `.PARTIAL` (read failed) marker entries.
The ZIP is always well-formed. It returns **200 even when no logs exist yet**
(all entries `.MISSING`); **404** means the run does not exist. Standard bearer auth.

## Command surface (proposed)

`forgejo actions runs logs <run-id> [--repo owner/repo] [flags]`

- **Default mode (open decision — see below):** either print concatenated
  per-job logs to stdout, or save the ZIP to a file.
- `--job <id|name> [--attempt N]` — emit only one job (filter ZIP entries; the
  job-level `GET …/actions/jobs/{job_id}/logs` endpoint can be used later for
  Range-streaming a single job).
- `--list` — do not fetch bodies; print the run's jobs + per-job log
  availability (structured → uses OutputService: json/table/plain).
- `--save [<path>]` (when print is default) / `--print` (when save is default) —
  the non-default mode is always reachable explicitly.

`.MISSING` / `.PARTIAL` marker text is always surfaced so a still-running or
empty run is never silently empty.

## Architecture (service-interface-first loop)

1. **Interface** — `internal/shared/interface.go`, `ForgejoService`:
   ```go
   // GetActionRunLogs streams the ZIP of per-job logs for a workflow run (raw HTTP; no SDK method).
   GetActionRunLogs(owner, repo string, runID int64) (io.ReadCloser, error)
   ```
2. **Implementation** — `internal/forgejo/service.go`, `forgejoImpl`: perform a
   **CLI-owned raw GET** to `{baseURL}/api/v1/repos/{o}/{r}/actions/runs/{id}/logs`
   with the stored bearer token, returning `resp.Body` (caller closes). The SDK
   client's raw methods (`getResponseReader`) are unexported and there is no
   exported raw-request helper, so the CLI cannot reuse them — it builds the
   request itself, reusing its existing base-URL + token config. Inject an
   `*http.Client` (or `http.RoundTripper`) for testability.
   *(Longer-term refinement, out of scope here: ask forgejo-sdk to export a raw
   reader method so the CLI doesn't carry its own HTTP path.)*
3. **Mocks** — `just mocks` regenerates the `ForgejoService` mock; command unit
   tests stub `GetActionRunLogs` to return a canned ZIP `io.ReadCloser`.
4. **Command** — new `commands/actions/runs.go`: parse `--repo` + run id via
   `shared.ParseCommandContext(cmd, true)` (gives `ctx.Index`); call the service;
   print mode iterates the ZIP with `archive/zip`; save mode streams to file;
   `--list` renders via OutputService. **Raw log bytes bypass OutputService**
   (it only JSON-encodes) — they go straight to stdout/file.
5. **Tests** — unit (mocked reader) + **integration** (`//go:build integration`,
   ephemeral Forgejo via the existing harness): dispatch a workflow, wait for a
   run, fetch logs, assert a known job entry is present. This integration test
   is blocked by the 15.0.3 unavailability (see correction banner above).

## Edge cases

- 200 with only `.MISSING` → print "no logs yet (run in progress or logs cleaned
  up)"; exit 0 (not empty/silent).
- 404 → run does not exist → `outputSvc.PrintError` + exit 1.
- Streaming: `archive/zip` needs the central directory; with no `Content-Length`
  the body is buffered once (acceptable; runs are bounded). Note for very large runs.

## Open decision (blocks #43)

The **default** behavior of `actions runs logs <run-id>`:

- **A — print** concatenated per-job logs to stdout (pipe/LLM-friendly; matches
  the CLI's LLM-friendly ethos and "logs lesen").
- **B — save** the ZIP to `run-<run-id>-logs.zip` (matches the API's native
  attachment shape; matches the research recommendation).

The other mode (`--save` / `--print`) is available regardless; `--job` and
`--list` are orthogonal.
