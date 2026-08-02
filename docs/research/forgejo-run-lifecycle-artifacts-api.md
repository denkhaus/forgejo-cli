# Forgejo / Gitea REST API — Run Lifecycle, Artifacts & Cross-Scope Run Listing

> **Research only — no implementation.**
> Purpose: decide which workflow-run capabilities `forgejo-cli` can expose via raw HTTP (the
> `forgejo-sdk` exposes *none* of the capabilities below — confirmed by grepping the SDK at
> `/home/denkhaus/dev/gomodules/forgejo-sdk`; the SDK currently covers only runner management,
> action secrets/variables, and `WorkflowDispatch`).

## Sources of evidence

| Source | What it is | Authority |
|---|---|---|
| `https://gitea.com/swagger.v1.json` (Gitea **1.27.0+dev**) | Live OpenAPI/Swagger spec for the Gitea REST API | **Primary** — exact paths, methods, operationIds |
| Gitea issue [`go-gitea/gitea#35939`](https://github.com/go-gitea/gitea/issues/35939) "API Method - Cancel action run" | Feature request confirming cancel is **not** implemented | Confirms an absence |
| Gitea issue [`go-gitea/gitea#32124`](https://github.com/go-gitea/gitea/issues/32124) (closed by #33510) "Add API Support to Download Artifacts" | Artifact download was added | Confirms artifact endpoints exist |
| Local `forgejo-sdk` (`../forgejo-sdk`) | The Go SDK the CLI dogfoods | Confirms the SDK gap |

**Forgejo is a soft fork of Gitea and tracks the Gitea REST API closely; the Actions API code
is largely shared — so a current Forgejo instance exposes *most* of the same paths. This is not
absolute, though: known Forgejo fork divergences exist (e.g. rerun and workflows listing are
Gitea-only, absent even at Forgejo v16.0 — see the banner below and
`2026-07-23-actions-api-capabilities.md`). Re-verify each endpoint on the target Forgejo version
before relying on a Gitea-swagger path.** (Per repo convention, Gitea docs/source are valid
starting evidence, not a parity guarantee.)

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
| 1 | Cancel a workflow run | — | **NOT EXPOSED** | No | **Out of scope** (impossible via API) |
| 2a | Re-run a whole workflow run | `POST /repos/{owner}/{repo}/actions/runs/{run}/rerun` (`rerunWorkflowRun`) | Gitea ≥1.27; **not Forgejo** ⚠ | No | **Blocked** (ADR 0010) |
| 2b | Re-run a single job | `POST /repos/{owner}/{repo}/actions/runs/{run}/jobs/{job_id}/rerun` | Gitea ≥1.27; **not Forgejo** ⚠ | No | **Blocked** (ADR 0010) |
| 3 | Approve / reject a pending deployment-review run | — | **NOT EXPOSED** | No | **Out of scope** (impossible via API) |
| 4a | List run artifacts | `GET /repos/{owner}/{repo}/actions/runs/{run}/artifacts` | **YES** | No | **Feasible** (raw HTTP) |
| 4b | Get a single artifact | `GET /repos/{owner}/{repo}/actions/artifacts/{artifact_id}` | **YES** | No | **Feasible** |
| 4c | Download an artifact (zip) | `GET /repos/{owner}/{repo}/actions/artifacts/{artifact_id}/zip` → **302** redirect to blob storage | **YES** | No | **Feasible** (must follow redirect) |
| 4d | Delete an artifact | `DELETE /repos/{owner}/{repo}/actions/artifacts/{artifact_id}` (`deleteArtifact`) | **YES** | No | **Feasible** (raw HTTP) |
| 5a | Org-scope run listing | `GET /orgs/{org}/actions/runs` ("Get org-level workflow runs") | **YES** | No | **Feasible** (raw HTTP) |
| 5b | User-scope run listing | `GET /user/actions/runs` ("Get workflow runs") | **YES** | No | **Feasible** (raw HTTP) |
| 5c | Admin / site-scope run listing | `GET /admin/actions/runs` ("Lists all runs") | **YES** | No | **Feasible** (raw HTTP, admin token) |
| 5d | Admin / site-scope job listing (bonus) | `GET /admin/actions/jobs` ("Lists all jobs") | **YES** | No | **Feasible** (raw HTTP, admin token) |

### Supporting endpoints that surfaced during research (useful for the same CLI surface)

| Capability | Endpoint + Method |
|---|---|
| List jobs of a run | `GET /repos/{owner}/{repo}/actions/runs/{run}/jobs` |
| List jobs of a specific attempt | `GET /repos/{owner}/{repo}/actions/runs/{run}/attempts/{attempt}/jobs` |
| List all admin jobs (site scope) | `GET /admin/actions/jobs` |
| Admin runners / registration token | `GET /admin/actions/runners`, `POST /admin/actions/runners/registration-token` |

---

## Detail per capability

### 1. Cancel a workflow run — NOT EXPOSED
No `…/actions/runs/{run}/cancel` path exists in the swagger (searching the spec for "cancel"
surfaces only `POST /repos/{owner}/{repo}/pulls/{index}/reviews/{id}/undismissals`, unrelated).
Gitea issue **#35939 "API Method - Cancel action run"** is an open feature request proposing
exactly `POST /repos/{owner}/{repo}/actions/runs/{run_id}/cancel`, which confirms the endpoint
does not exist today. A CLI cancel command would have no API to call.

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

### 4. Artifacts — EXPOSED (list / get / download / delete)
Added via Gitea PR #33510 (closing artifact-download feature request #32124):
- List: `GET /repos/{owner}/{repo}/actions/runs/{run}/artifacts` → artifact list.
- Download: `GET /repos/{owner}/{repo}/actions/artifacts/{artifact_id}/zip` returns a
  **302 redirect** to the blob storage URL — the CLI must follow redirects (`-L`) and stream
  to a file. Token auth is respected on the initial call.
- Delete: `DELETE /repos/{owner}/{repo}/actions/artifacts/{artifact_id}` (`deleteArtifact`).
All feasible via raw HTTP; the redirect-follow on download is the only wrinkle.

### 5. Cross-scope run listing — EXPOSED at org, user, and admin scopes
- Org: `GET /orgs/{org}/actions/runs` ("Get org-level workflow runs").
- User: `GET /user/actions/runs` ("Get workflow runs") — the authenticated user's own runs.
- Admin/site: `GET /admin/actions/runs` ("Lists all runs") + `GET /admin/actions/jobs`.
These all return the same run/job models as repo-scoped listing. The SDK only exposes
repo-scoped listing, so org/user/admin listing is pure net-new value via raw HTTP.

---

## Recommendation

**Blocked — Forgejo fork divergence (ADR 0010):**
- Rerun workflow run + rerun single job (#2a, #2b) — Gitea-only; absent even on Forgejo v16.0.
  Revisit when Forgejo registers the route (re-probe), **not** on a Gitea-base bump.

**CLI-feasible (raw HTTP, SDK lacks them):**
- Artifact list / get / download / delete (#4a–d) — follow the 302 on download
- Org-, user-, and admin-scope run/job listing (#5a–d) — high value, fills the SDK's
  biggest gap

**Out of scope (no API exists):**
- Cancel a workflow run (#1) — tracked as open Gitea issue #35939; revisit once landed
- Approve/reject deployment-review run (#3) — no deployment-approval API in Gitea/Forgejo

**Notes for implementation (if/when pursued):**
- All feasible endpoints are reachable with a standard bearer token (`Authorization: token …`);
  admin endpoints require an admin-scoped token.
- Implement behind the existing `ForgejoService` interface as new methods that issue raw HTTP
  via the SDK's underlying transport (or a thin `*http.Client` wrapper), then surface as
  `actions` subcommands.
- Re-fetch the **Forgejo** swagger (not just Gitea) at implementation time to confirm
  parity for the target Forgejo version — the Actions API is shared but version drift is
  possible on older Forgejo releases.

## Version / caveats
- Evidence swagger version: **Gitea 1.27.0+dev-548-gaa72e6397e** (`https://gitea.com/swagger.v1.json`).
- forgejo-sdk inspected at `/home/denkhaus/dev/gomodules/forgejo-sdk` — confirmed it exposes
  none of #1–#5 (only runners, secrets, variables, `WorkflowDispatch`).
- Cancel (#1) and deployment approval (#3) absences are definitive against the current spec;
  both may arrive in future Gitea/Forgejo versions.
