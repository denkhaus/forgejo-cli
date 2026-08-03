# Forgejo / Gitea REST API — Run Lifecycle, Artifacts & Cross-Scope Run Listing

> **Research only — no implementation.**
> Purpose: decide which workflow-run capabilities `forgejo-cli` can expose via raw HTTP (the
> `forgejo-sdk` exposes *none* of the capabilities below — confirmed by grepping the SDK at
> `/home/denkhaus/dev/gomodules/forgejo-sdk`; the SDK currently covers only runner management,
> action secrets/variables, and `WorkflowDispatch`).

> **🟢 STATUS UPDATE (2026-08-03) — version-gated capabilities UNBLOCKED.** The
> live instance is now **Forgejo v16** and the SDK is bumped to
> **v2.4.1-forgejo-16.0.2** (commit `24a39c5`), which now ships
> `CancelActionRun`, `DeleteActionRun`, `ListActionRunJobs`, run/job logs, and the
> full artifacts surface. The matrix rows marked "Out of scope for 15.0.3 (require
> Forgejo 16.0+)" — **cancel (#1)** and **artifacts (#4a–d)** — plus delete-run are
> now CLI-feasible (via the SDK, not raw HTTP). The **fork-divergence** rows are
> unchanged: **rerun (#2a/#2b)** stays parked (#119, ADR 0010) and **org/user
> listing (#5a/b)** stays absent in all Forgejo versions. Implementation plan:
> [`docs/plans/0001-actions-v16-unblock.md`](../plans/0001-actions-v16-unblock.md).

## Sources of evidence

| Source | What it is | Authority |
|---|---|---|
| `https://gitea.com/swagger.v1.json` (Gitea **1.27.0+dev**) | Live OpenAPI/Swagger spec for the Gitea REST API | **Primary** — exact paths, methods, operationIds |
| Gitea issue [`go-gitea/gitea#35939`](https://github.com/go-gitea/gitea/issues/35939) "API Method - Cancel action run" | Feature request confirming cancel is **not** implemented | Confirms an absence |
| Gitea issue [`go-gitea/gitea#32124`](https://github.com/go-gitea/gitea/issues/32124) (closed by #33510) "Add API Support to Download Artifacts" | Artifact download was added | Confirms artifact endpoints exist |
| Local `forgejo-sdk` (`../forgejo-sdk`) | The Go SDK the CLI dogfoods | Confirms the SDK gap |

**Forgejo is a soft fork of Gitea, but fork divergences exist** (e.g. rerun and workflows listing are Gitea-only, absent even at Forgejo v16.0 — see the banner below and `2026-07-23-actions-api-capabilities.md`). Gitea docs/swagger are valid starting evidence, not a parity guarantee — re-verify each endpoint by live probe against the target Forgejo version (per ADR 0011).**

---

## Capability matrix

> ⚠️ **Verification (2026-08-02) — see [ADR 0010](../adr/0010-actions-rerun-parked-upstream-blocked.md).**
> The #2a/#2b rerun endpoints are a **Forgejo fork divergence**, not a version lag: Gitea ships them
> (≥ 1.27), **Forgejo does not** — confirmed absent on the deployed **Forgejo 15.0.3** (GET/POST → 404;
> chi-405 discriminator) **and** on **Forgejo v16.0** (plain-404 probe, per
> `2026-07-23-actions-api-capabilities.md`). On 15.0.3 rerun is web-UI-only and rejects API tokens
> (POST → 303 `/user/login`; needs session + CSRF). **#119 is parked upstream-blocked** until Forgejo
> itself registers the route — an instance/Gitea-base upgrade will **not** unblock it.

| # | Capability | Endpoint + Method | Exposed? | SDK has it? | CLI-feasible? |
|---|---|---|---|---|---|
| 1 | Cancel a workflow run | — | **Forgejo 16.0+ only** (absent in 15.0.3) | No | **Out of scope for 15.0.3** (requires raw HTTP, available in v16+) |
| 2a | Re-run a whole workflow run | `POST /repos/{owner}/{repo}/actions/runs/{run}/rerun` (`rerunWorkflowRun`) | Gitea ≥1.27; **not Forgejo** ⚠ | No | **Blocked** (ADR 0010) |
| 2b | Re-run a single job | `POST /repos/{owner}/{repo}/actions/runs/{run}/jobs/{job_id}/rerun` | Gitea ≥1.27; **not Forgejo** ⚠ | No | **Blocked** (ADR 0010) |
| 3 | Approve / reject a pending deployment-review run | — | **NOT EXPOSED** | No | **Out of scope** (impossible via API) |
| 4a | List artifacts | `GET /repos/{owner}/{repo}/actions/artifacts` | **Forgejo 16.0+ only** (absent in 15.0.3) | No | **Out of scope for 15.0.3** (requires raw HTTP, available in v16+) |
| 4b | Get a single artifact | `GET /repos/{owner}/{repo}/actions/artifacts/{id}` | **Forgejo 16.0+ only** (absent in 15.0.3) | No | **Out of scope for 15.0.3** (requires raw HTTP, available in v16+) |
| 4c | Download an artifact (zip) | `GET /repos/{owner}/{repo}/actions/artifacts/{id}/zip` → **302** redirect to blob storage | **Forgejo 16.0+ only** (absent in 15.0.3) | No | **Out of scope for 15.0.3** (requires raw HTTP + redirect following, available in v16+) |
| 4d | Delete an artifact | `DELETE /repos/{owner}/{repo}/actions/artifacts/{id}` (`deleteArtifact`) | **Forgejo 16.0+ only** (absent in 15.0.3) | No | **Out of scope for 15.0.3** (requires raw HTTP, available in v16+) |
| 5a | Org-scope run listing | `GET /orgs/{org}/actions/runs` ("Get org-level workflow runs") | **NO** (admin-scope only in Forgejo) | No | **Out of scope** (org/user listing not available in Forgejo) |
| 5b | User-scope run listing | `GET /user/actions/runs` ("Get workflow runs") | **NO** (admin-scope only in Forgejo) | No | **Out of scope** (org/user listing not available in Forgejo) |
| 5c | Admin / site-scope run listing | `GET /admin/actions/runs` ("Lists all runs") | **YES** (swagger-derived, not live-verified) | No | **Untested** — requires live probe per ADR 0011 (matrix: ❓ UNTESTED) |
| 5d | Admin / site-scope job listing (bonus) | `GET /admin/actions/jobs` ("Lists all jobs") | **YES** (swagger-derived, not live-verified) | No | **Untested** — requires live probe per ADR 0011 (matrix: ❓ UNTESTED) |

### Supporting endpoints that surfaced during research (useful for the same CLI surface)

| Capability | Endpoint + Method |
|---|---|
| List jobs of a run | `GET /repos/{owner}/{repo}/actions/runs/{run}/jobs` |
| List jobs of a specific attempt | `GET /repos/{owner}/{repo}/actions/runs/{run}/attempts/{attempt}/jobs` |
| List all admin jobs (site scope) | `GET /admin/actions/jobs` |
| Admin runners / registration token | `GET /admin/actions/runners`, `POST /admin/actions/runners/registration-token` |

---

## Detail per capability

### 1. Cancel a workflow run — EXPOSED (Forgejo 16.0+ only)
> ⚠️ **Status on Forgejo 15.0.3:** NOT EXPOSED. Probing the live instance shows this endpoint does not exist on 15.0.3 (route not registered). The cancel API was added in Forgejo 16.0; see the matrix table for version availability.
> 
> A CLI cancel command would require Forgejo 16.0+ and is not feasible on 15.0.3.

The cancel endpoint `POST /repos/{owner}/{repo}/actions/runs/{run_id}/cancel` exists in Forgejo 16.0+, addressing the open Gitea feature request #35939 "API Method - Cancel action run".

### 2. Re-run a workflow run / single job — EXPOSED (Gitea ≥1.27 only) ⚠

> ⚠ **Status on the deployed Forgejo 15.0.3 (`gitea-1.22.0`): NOT in the API.** Verified
> 2026-08-02 by probing the live instance: both endpoints 404 on GET/POST (route not
> registered); the web routes exist but redirect API-token requests to `/user/login`. Rerun is
> web-UI-only on this version. This is a **Forgejo fork divergence**, not a version lag — also
> plain-404 on **Forgejo v16.0** (see `2026-07-23-actions-api-capabilities.md`); a Gitea-base
> bump will not add it. **#119 parked — see [ADR 0010](../adr/0010-actions-rerun-parked-upstream-blocked.md).**

- Whole run: `POST /repos/{owner}/{repo}/actions/runs/{run}/rerun` — operationId
  `rerunWorkflowRun`, summary "Reruns an entire workflow run".
- Single job: `POST /repos/{owner}/{repo}/actions/runs/{run}/jobs/{job_id}/rerun`.
Both are repo-scoped, return no body (204/200), and require write access. Straightforward
raw-HTTP POSTs for the CLI — **once Forgejo itself ships the route (not merely a Gitea-base bump)**.

### 3. Approve / reject pending deployment-review run — NOT EXPOSED
Gitea/Forgejo has **not** implemented GitHub's deployment-protection-rules / environment
approval API. The only `APPROVED`/`PENDING`/`REQUEST_CHANGES` semantics in the spec are
`CreatePullReviewOptions` for **pull-request reviews** (`POST …/pulls/{index}/reviews`),
which is a different feature. There is no `…/actions/runs/{run}/approvals` or
`…/deployments` approval path. Out of scope for the CLI.

### 4. Artifacts — EXPOSED (list / get / download / delete) — Forgejo 16.0+ only
> ⚠️ **Status on Forgejo 15.0.3:** NOT EXPOSED. Probing the live instance shows these endpoints do not exist on 15.0.3 (routes not registered). The artifacts API was added in Forgejo 16.0; see the matrix table for version availability.
> 
> A CLI artifacts command would require Forgejo 16.0+ and is not feasible on 15.0.3.

Added via Gitea PR #33510 (closing artifact-download feature request #32124):
- List: `GET /repos/{owner}/{repo}/actions/artifacts` → artifact list.
- Download: `GET /repos/{owner}/{repo}/actions/artifacts/{id}/zip` returns a
  **302 redirect** to the blob storage URL — the CLI must follow redirects (`-L`) and stream
  to a file. Token auth is respected on the initial call.
- Delete: `DELETE /repos/{owner}/{repo}/actions/artifacts/{id}` (`deleteArtifact`).
All feasible via raw HTTP once Forgejo 16.0+ is available; the redirect-follow on download is the only wrinkle.

### 5. Cross-scope run listing — FORK DIVERGENCE (admin-scope only in Forgejo)
> ⚠️ **Status on Forgejo 15.0.3 and 16.0+:** NOT EXPOSED for org/user scopes. Probing the live instance shows these endpoints do not exist on 15.0.3 (routes not registered). Unlike Gitea, Forgejo only exposes admin-scope run listing; org/user listing is absent in all Forgejo versions. This is a **fork divergence**, not a version gate.
> 
> A CLI org/user run listing command is **not feasible in any Forgejo version** (unlike cancel/artifacts, which are genuinely 16.0+-gated). See ADR 0010 for the similar rerun fork-divergence case.

- **Admin/site only (swagger-derived, not live-verified):** `GET /admin/actions/runs` ("Lists all runs") + `GET /admin/actions/jobs`.
  > ⚠️ **Verification status:** These endpoints are swagger-derived but not live-verified (see matrix: ❓ UNTESTED). Under ADR 0011, they should be probed before CLI implementation.
- Org: `GET /orgs/{org}/actions/runs` — **NOT available in Forgejo** (Gitea-only)
- User: `GET /user/actions/runs` — **NOT available in Forgejo** (Gitea-only)
The admin endpoints return the same run/job models as repo-scoped listing. The SDK only exposes
repo-scoped listing, so admin listing is pure net-new value via raw HTTP (version unverified).

---

## Recommendation

**Blocked — Fork divergences (not version-gated):**
- Rerun workflow run + rerun single job (#2a, #2b) — Gitea-only; absent in all Forgejo versions (ADR 0010)
- Org- and user-scope run/job listing (#5a–b) — Gitea-only; absent in all Forgejo versions (admin-scope only in Forgejo)
  Revisit when Forgejo registers these routes (re-probe), **not** on a Gitea-base bump.

**Out of scope for Forgejo 15.0.3 (require Forgejo 16.0+):**
- Cancel a workflow run (#1) — Added in Forgejo 16.0+; not available on 15.0.3
- Artifact list / get / download / delete (#4a–d) — Added in Forgejo 16.0+; not available on 15.0.3
- Admin-scope run/job listing (#5c) — Swagger-derived but not live-verified (matrix: ❓ UNTESTED). Requires live probe before CLI implementation per ADR 0011.

**Out of scope (no API exists in any version):**
- Approve/reject deployment-review run (#3) — no deployment-approval API in Gitea/Forgejo

**Forgejo 16.0+ candidates (when the instance is upgraded):**
- Cancel (#1) and Artifacts (#4a–d) — Become CLI-feasible once Forgejo 16.0+ is deployed. Revisit these after the infra upgrade (#94).

**Notes for implementation (if/when pursued):**
- All feasible endpoints are reachable with a standard bearer token (`Authorization: token …`);
  admin endpoints require an admin-scoped token.
- Implement behind the existing `ForgejoService` interface as new methods that issue raw HTTP
  via the SDK's underlying transport (or a thin `*http.Client` wrapper), then surface as
  `actions` subcommands.
- Re-verify endpoints by **live probe** against the target Forgejo instance per **ADR 0011** — do not rely on swagger parity assumptions. The Actions API is shared between Gitea and Forgejo, but version drift and fork divergences exist.

## Version / caveats
- Evidence swagger version: **Gitea 1.27.0+dev-548-gaa72e6397e** (`https://gitea.com/swagger.v1.json`).
- forgejo-sdk inspected at `/home/denkhaus/dev/gomodules/forgejo-sdk` — confirmed it exposes
  none of #1–#5 (only runners, secrets, variables, `WorkflowDispatch`).
- Cancel (#1) and deployment approval (#3) absences are definitive against the current spec;
  both may arrive in future Gitea/Forgejo versions.
