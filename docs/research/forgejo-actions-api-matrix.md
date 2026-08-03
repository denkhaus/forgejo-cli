# Forgejo Actions API Matrix — Live-Verified Capabilities

**Date:** 2026-08-02  
**Instance:** `git.cluster.mirtuell.net` → **Forgejo 15.0.3+gitea-1.22.0** (15.0.3 column)  
**16.0+ Verification:** codeberg.org (Forgejo 16.0.0-dev) + v16.0 release blog (16.0+ column)  
**Method:** Authenticated live probes against named instances + cross-reference with Gitea API docs  
**Purpose:** Single source of truth for Forgejo Actions API availability

> **🟢 STATUS UPDATE (2026-08-03) — UNBLOCKED (version-gated routes).** The live
> instance is now **Forgejo v16**; the CLI SDK is bumped to
> **v2.4.1-forgejo-16.0.2** (commit `24a39c5`). The **16.0+-only** rows below
> (logs, jobs, cancel, artifacts, delete-run) are now live and CLI-implementable.
> **Rerun** and **org/user run listing** stay ❌ — those are Forgejo fork
> divergences (absent in *all* versions), not version gates. Implementation plan:
> [`docs/plans/0001-actions-v16-unblock.md`](../plans/0001-actions-v16-unblock.md).
> The 15.0.3 / codeberg-v16-dev probe columns below remain the historical record.

---

## ⚠️ Critical Methodology Rule

**Gitea ≠ Forgejo Parity is NOT Assumed**

- Forgejo is a soft fork of Gitea, but **Actions APIs have fork divergences**
- **NEVER assume** a Gitea-swagger endpoint exists in Forgejo
- **ALWAYS verify** by live probe against the target Forgejo version
- See **ADR 0011** for the formal decision on this methodology

---

## Verification Method

Forgejo returns **two distinct 404s** — the difference is decisive:

| Response | Meaning |
|---|---|
| JSON `{"message":"resource does not exist"}` (`application/json`) | Route **is registered**; the specific resource wasn't found (wrong id). |
| Plain-text `404 page not found` (`text/plain`) | Route **is not registered** in the router at all. |

**ID Gotcha:** `GET /actions/runs/{id}` takes the **internal DB id** (e.g., `2119`), *not* the run-number the CLI displays (`119`). Any SDK/CLI method keyed on a user-visible run-number must translate (list-and-match, or internal-id fetch).

---

## API Availability Matrix

### REPO Scope (Workflow Runs & Jobs)

| Capability | Endpoint | Forgejo 15.0.3 | Forgejo 16.0+ | Notes |
|---|---|---|---|---|
| **List runs** | `GET /repos/{owner}/{repo}/actions/runs` | ✅ YES | ✅ YES | Standard pagination (`page`, `limit`) |
| **View run** | `GET /repos/{owner}/{repo}/actions/runs/{id}` | ✅ YES | ✅ YES | Returns full `ActionRun` object |
| **List jobs** | `GET /repos/{owner}/{repo}/actions/runs/{id}/jobs` | ❌ NO | ✅ YES | Added in Forgejo 16.0 |
| **View job** | `GET /repos/{owner}/{repo}/actions/jobs/{id}` | ❌ NO | ✅ YES | Added in Forgejo 16.0 |
| **Cancel run** | `POST /repos/{owner}/{repo}/actions/runs/{id}/cancel` | ❌ NO | ✅ YES | Added in Forgejo 16.0 |
| **Rerun run** | `POST /repos/{owner}/{repo}/actions/runs/{run}/rerun` | ❌ NO | ❌ NO | **Gitea-only** — absent in all Forgejo versions |
| **Rerun job** | `POST /repos/{owner}/{repo}/actions/runs/{run}/jobs/{id}/rerun` | ❌ NO | ❌ NO | **Gitea-only** — absent in all Forgejo versions |
| **Approve run** | `POST /repos/{owner}/{repo}/actions/runs/{id}/approve` | ❌ NO | ❌ NO | No API anywhere (UI-only) |
| **Run logs (run-level)** | `GET /repos/{owner}/{repo}/actions/runs/{id}/logs` | ❌ NO | ✅ YES | Forgejo-specific; Gitea lacks this |
| **Run logs (job-level)** | `GET /repos/{owner}/{repo}/actions/jobs/{id}/logs` | ❌ NO | ✅ YES | Both projects ship this in current releases (16.0+) |

### REPO Scope (Artifacts)

| Capability | Endpoint | Forgejo 15.0.3 | Forgejo 16.0+ | Notes |
|---|---|---|---|---|
| **List artifacts** | `GET /repos/{owner}/{repo}/actions/artifacts` | ❌ NO | ✅ YES | Added in Forgejo 16.0 |
| **Get artifact** | `GET /repos/{owner}/{repo}/actions/artifacts/{id}` | ❌ NO | ✅ YES | Added in Forgejo 16.0 |
| **Download artifact** | `GET /repos/{owner}/{repo}/actions/artifacts/{id}/zip` | ❌ NO | ✅ YES | Streams ZIP archive |
| **Delete artifact** | `DELETE /repos/{owner}/{repo}/actions/artifacts/{id}` | ❌ NO | ✅ YES | Added in Forgejo 16.0 |

### REPO Scope (Workflow Dispatch)

| Capability | Endpoint | Forgejo 15.0.3 | Forgejo 16.0+ | Notes |
|---|---|---|---|---|
| **Dispatch workflow** | `POST /repos/{owner}/{repo}/actions/workflows/{filename}/dispatches` | ✅ YES | ✅ YES | Live-verified (returns 405 on GET, confirming POST route) |

### ORG/USER Scope (Cross-Scope Run Listing)

| Capability | Endpoint | Forgejo 15.0.3 | Forgejo 16.0+ | Notes |
|---|---|---|---|---|
| **List org runs** | `GET /orgs/{org}/actions/runs` | ❌ NO | ❌ NO | **Admin-only scope** in Forgejo |
| **List user runs** | `GET /user/actions/runs` | ❌ NO | ❌ NO | **Admin-only scope** in Forgejo |

### Untested / Gaps

| Capability | Endpoint | Forgejo 15.0.3 | Forgejo 16.0+ | Notes |
|---|---|---|---|---|
| **List admin runs** | `GET /admin/actions/runs` | ❓ UNTESTED | ❓ UNTESTED | Admin scope — existence not live-verified (swagger-derived only) |

### Missing Models (SDK Gap)

| Model | Forgejo 15.0.3 | Forgejo 16.0+ | Notes |
|---|---|---|---|---|
| **ActionArtifact** | ❌ NO | ✅ YES | Created alongside artifacts routes (v16-only) |
| **ActionJob** | ⚠️ SPARSE | ⚠️ SPARSE | Missing: conclusion, duration, runner fields (richer job info needs SDK extension) |

---

## Run-Logs Response Shape (Forgejo-Specific)

When the run-level logs endpoint `GET /repos/{owner}/{repo}/actions/runs/{id}/logs` returns 200 (available Forgejo 16.0+), the response body is a **ZIP archive** with the following structure:

### HTTP Headers

```
Content-Type:        application/zip
Content-Disposition: attachment; filename="run-{run_id}-logs.zip"
```

The ZIP is streamed directly to the response writer (no `Content-Length`).

### ZIP Internal Structure

**One entry per job** in the run (the latest/current attempt of each job). No separate metadata/JSON manifest — per-job problems are encoded as **marker entries**.

#### Entry Filename Convention

```
{job-name}-{job-id}-attempt-{N}.log
```

- `job-name` — sanitized: control bytes (`<0x20`, `0x7f`), `/`, and `\` are stripped; UTF-8 passes through; empty after sanitizing becomes literal `job`
- `job-id` — numeric job ID (prevents collisions when two jobs share a name)
- `N` — the job's **current attempt number** (`job.Attempt`)

Examples: `build-42-attempt-1.log`, `test (matrix)-57-attempt-2.log`

#### Marker Entries (No Separate Manifest)

Per-job problems are encoded inline as **marker entries** — same `{name}-{id}-attempt-{N}` prefix, but a different extension and a short human-readable body:

| Condition | Extension | Body Example |
|-----------|-----------|--------------|
| Job not executed yet (`TaskID == 0`) | `.MISSING` | `job has not been executed yet\n` |
| Task lookup failed | `.MISSING` | `task lookup failed: <err>\n` |
| Logs expired (`task.LogExpired`) | `.MISSING` | `logs have been cleaned up\n` |
| Log storage open failed | `.MISSING` | `log open failed: <err>\n` |
| Zip entry create failed | `.MISSING` | `zip entry create failed: <err>\n` |
| Log read failed mid-stream (`io.Copy`) | `.PARTIAL` | `log read failed mid-stream: <err>\n` |

**Crucial behavior:** The ZIP is **always well-formed** even when some jobs have no logs — every job is represented by either a `.log` entry (real content) or a `.MISSING`/`.PARTIAL` marker.

### Status Codes (Run-Level)

| Code | When |
|------|------|
| 200 | Run found and belongs to repo. ZIP streamed (marker entries encode per-job failures). |
| 401 | Not authenticated. |
| 403 | Authenticated but lacking permission. |
| 404 | Run ID does not exist, OR run exists but belongs to a different repo (`run.RepoID` mismatch). |
| 500 | `WriteRunLogsZip` hard-failed (e.g. could not load jobs). Headers already sent → client sees truncated ZIP. |

**Important:** A run that is still in-progress returns **200** with `.MISSING` marker entries, not 404. 404 means only "the run itself doesn't exist (in this repo)."

### Query Parameters

- **Run-level:** None (path params only: `owner`, `repo`, `run_id`)
- **Job-level:** Optional `?attempt=N` — 1-based attempt number matching the `attempt` field from job-listing endpoints. Omit to get the latest attempt.

### Job-Level Logs (Both Forgejo and Gitea)

The job-level endpoint `GET /repos/{owner}/{repo}/actions/jobs/{id}/logs` returns:

```
Content-Type:  text/plain; charset=utf-8     (Forgejo pins this explicitly)
Accept-Ranges: bytes                          (HTTP Range support)
```

- **200** full body, or **206 Partial Content** for `Range:` requests
- Download filename: `job-{job_id}-attempt-{N}.log`
- **404** for job not found / wrong repo / **job not executed yet** / **logs expired** (unlike the run-level ZIP, which represents these conditions as `.MISSING` entries inside a 200)

---

## Upstream-Blocked Capabilities

The following capabilities are **NOT available in any Forgejo version**:

### Fork Divergences (Gitea has them, Forgejo doesn't)

- **Rerun (run/job):** Gitea-only endpoints, absent even at Forgejo v16.0
- **Org/User run listing:** Admin-scope only in Forgejo (unlike Gitea)

### Not Implemented Anywhere

- **Approve run:** No API anywhere (UI-only capability in both Gitea and Forgejo)

---

## Related Documentation

- **ADR 0010:** Park actions rerun (#119) as upstream-blocked
- **ADR 0011:** Verify Forgejo endpoints by live probe, not Gitea-swagger parity
- **`2026-07-23-actions-api-capabilities.md`:** Original live-probe research (Forgejo 15.0.3)
- **`forgejo-run-lifecycle-artifacts-api.md`:** Gitea-swagger-derived research (over-claims corrected in this PR)
- **`sdk-actions-runner-audit.md`:** SDK gap analysis (false rerun claim corrected in this PR)
- **`docs/prototype/actions-runs-logs.md`:** Run-logs command prototype (see 16.0+ correction banner)

---

## Lessons Learned

### The False-Parity Error (Issue #119)

**What happened:**
- Research doc `forgejo-run-lifecycle-artifacts-api.md` assessed rerun as **"Feasible (raw HTTP)"** based on **Gitea 1.27.0+dev swagger**
- Issue #119 implemented rerun, but **live probing Forgejo 15.0.3 returned plain-404** — route not registered
- The route is **absent even at Forgejo v16.0** — this is a **fork divergence**, not a version lag

**Root causes:**
1. **Primary evidence was Gitea-swagger** with a "re-verify" caveat that wasn't followed
2. **Live verification was skipped** before implementation
3. **No formal methodology** prevented the false-parity assumption

**Prevention (ADR 0011):**
- **ALWAYS verify Forgejo endpoints by live probe** against the target version
- **NEVER assume Gitea-swagger paths exist in Forgejo**
- **Document methodology** in research docs (probe method, discriminators)

### Documentation Correction (This PR)

This matrix corrects false claims in:
- **`sdk-actions-runner-audit.md`** (§5): "Forgejo REST supports rerun/approve/cancel" → **false** (live-verified; see ADR 0011)
- **`forgejo-run-lifecycle-artifacts-api.md`**: Over-claims org/user run listing → **corrected** (now notes fork divergence, not version-gated)
- **`docs/prototype/actions-runs-logs.md`**: "works on Forgejo 15.0.3" → **corrected** (correction banner added)
