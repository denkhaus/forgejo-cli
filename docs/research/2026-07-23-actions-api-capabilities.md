# Research: Forgejo Actions API capabilities for #58

**Date:** 2026-07-23 · **Question:** which #58 capabilities (run logs, rerun, artifacts, cross-scope runs, missing models) does the Forgejo API actually support?
**Instance under test:** `git.cluster.mirtuell.net` → **Forgejo 15.0.3+gitea-1.22.0** (`GET /api/v1/version`).
**Method:** authenticated live probes against the instance (token-auth, never echoed) + cross-reference against current Gitea Actions API docs and gitea issue #35176.

> **🟢 STATUS UPDATE (2026-08-03) — UNBLOCKED (version-gated routes).** The live
> instance `git.cluster.mirtuell.net` is now on **Forgejo v16**, and the CLI's SDK
> is bumped to **v2.4.1-forgejo-16.0.2** (commit `24a39c5`). The version-gated
> capabilities below — run/job logs, run jobs, artifacts (list/get/download/delete),
> cancel-run, delete-run — are now **implementable end-to-end**. **Rerun stays
> parked** (#119, ADR 0010): it is a Gitea-only fork divergence, absent even on v16.
> Implementation plan: [`docs/plans/0001-actions-v16-unblock.md`](../plans/0001-actions-v16-unblock.md).
> The 15.0.3 probe results below remain valid as the historical record.

## TL;DR

**#58 is blocked by the instance version (Forgejo 15.0.3); upgrading to v16.0 unlocks most of it.** **v16.0** (released **16 July 2026**) added workflow-run logs (run-level `runs/{id}/logs` + job-level `actions/jobs/{id}/logs`), jobs listing (`runs/{id}/jobs`), artifacts (list/download/delete), and **cancel-run** — confirmed live by probing codeberg.org (runs Forgejo 16.0.0-dev) **and** by the v16.0 release blog. **Still absent in Forgejo v16.0:** rerun (`runs/{id}/rerun` + `…/jobs/{id}/rerun`) and workflows listing (`actions/workflows`) — Gitea-only. Cross-scope org/user run listing also still absent (admin endpoints only). **Models:** the only genuinely-missing one is `ActionArtifact`, created alongside the artifacts routes above (v16-only).

## How to read the probes (methodology, reusable)

Forgejo returns **two distinct 404s** — the difference is decisive:

| Response | Meaning |
|---|---|
| JSON `{"message":"resource does not exist"}` (`application/json`) | Route **is registered**; the specific resource wasn't found (wrong id). |
| Plain-text `404 page not found` (`text/plain`) | Route **is not registered** in the router at all. |

**ID gotcha — that bit me:** `GET /actions/runs/{id}` takes the **internal DB id** (e.g. `2119`), *not* the run-number the CLI displays (`119`). `GET …/runs/119` → JSON 404; `GET …/runs/2119` → 200. Any SDK/CLI method keyed on a user-visible run-number must translate (list-and-match, or store the id).

## Live probe results — instance 15.0.3

Probed against `denkhaus/forgejo-cli`, real completed run id `2119` (CI run for PR #86). POST/DELETE used a fake id `999999999` so resource lookup fails *before* any side effect (safe — no rerun/cancel actually triggered).

| Route | Method | Status | Registered on 15.0.3? |
|---|---|---|---|
| `/repos/{o}/{r}/actions/runs` | GET | **200** | ✅ yes |
| `/repos/{o}/{r}/actions/runs/{id}` | GET | **200** (id=2119) | ✅ yes |
| `/repos/{o}/{r}/actions/runners` | GET | **200** (`[]`) | ✅ yes |
| `/repos/{o}/{r}/actions/runs/{id}/logs` (run-level) | GET | plain 404 | ❌ no |
| `/repos/{o}/{r}/actions/runs/{id}/jobs` | GET | plain 404 | ❌ no |
| `/repos/{o}/{r}/actions/runs/{id}/artifacts` | GET | plain 404 | ❌ no |
| `/repos/{o}/{r}/actions/jobs/{jid}/logs` (job-level) | GET | plain 404 | ❌ no |
| `/repos/{o}/{r}/actions/workflows` | GET | plain 404 | ❌ no |
| `/repos/{o}/{r}/actions/runs/{id}/rerun` | POST | plain 404 | ❌ no |
| `/repos/{o}/{r}/actions/runs/{id}/jobs/{jid}/rerun` | POST | plain 404 | ❌ no |
| `/repos/{o}/{r}/actions/runs/{id}/cancel` | POST | plain 404 | ❌ no |
| `/repos/{o}/{r}/actions/artifacts` · `/{id}` · `/{id}/zip` · `DELETE /{id}` | GET/DELETE | plain 404 | ❌ no |
| `/orgs/{org}/actions/runs` · `/users/{u}/actions/runs` · `/user/actions/runs` | GET | plain 404 | ❌ no |

Already in the fork and working on 15.0.3: **list/get runs, runners (CRUD), secrets + variables (repo/org/user/admin), workflow dispatch.**

## Upstream status (current Gitea Actions API docs + gitea#35176)

Routes that **do exist in current Gitea/Forgejo** but are absent on 15.0.3 → *upgrade-unlocks*:

- `GET /repos/{o}/{r}/actions/runs/{run}/jobs` → unblocks **#51** (jobs list)
- `GET /repos/{o}/{r}/actions/jobs/{job_id}/logs` (job-level) → unblocks **#49 / #58 logs** (confirmed by gitea issue #35176, which asks for *per-step* logs as an addition to this existing endpoint)
- `POST /repos/{o}/{r}/actions/runs/{run}/rerun` and `…/runs/{run}/jobs/{job_id}/rerun` → unblocks **#58 rerun**
- `GET /actions/artifacts`, `GET /actions/artifacts/{id}`, `GET …/artifacts/{id}/zip` (302 redirect), `DELETE …/artifacts/{id}` → unblocks **#58 artifacts** (+ `ActionArtifact` model)
- `DELETE /repos/{o}/{r}/actions/runs/{run}` → run delete
- `GET /actions/workflows`, `GET …/workflows/{id}`, `PUT …/workflows/{id}/enable|disable`, `POST …/dispatches` (with `return_run_details`) → workflow management
- `GET /admin/actions/jobs`, `GET /admin/actions/runs` → admin-scope (closest thing to cross-scope)

Routes **added in v16.0** (confirmed live on codeberg v16.0-dev + release blog) — implementable after upgrade:

- **Run-level logs** `GET runs/{id}/logs` ✅ — Forgejo has BOTH run-level and job-level (unlike Gitea, which is job-level only). `GetActionRunLogs` can stay run-scoped.
- **Job-level logs** `GET actions/jobs/{id}/logs` ✅
- **Jobs** `GET runs/{id}/jobs` ✅ → unblocks #51
- **Artifacts** `GET actions/artifacts` (returned **200** with real artifacts), `…/artifacts/{id}`, `…/{id}/zip` (302), `DELETE …/artifacts/{id}` ✅ → #58 artifacts + `ActionArtifact` model
- **Cancel-run** `POST runs/{id}/cancel` ✅ (401 token-required = registered) → partially resolves #47

Routes **absent even in Forgejo v16.0** (Gitea-only or not implemented):

- **Rerun** `POST runs/{run}/rerun` and `…/jobs/{job_id}/rerun` — plain 404 on codeberg v16.0-dev; Gitea has them, Forgejo does not (yet). Stays blocked.
- **Workflows listing/management** `GET actions/workflows` (+ enable/disable) — plain 404 on codeberg v16.0-dev; Gitea-only.
- **Cross-scope org/user run listing** (`/orgs/{org}/actions/runs`, `/users/{u}/actions/runs`, `/user/actions/runs`) — not in Forgejo; only admin endpoints (`/admin/actions/runs|jobs`) and the new token-scoped `/actions/run`. #58's `ListOrgActionRuns`/`ListMyActionRuns` → reframe to admin scope or drop.

## Recommendations

1. **Reframe #58 from "implement now" to "blocked on instance upgrade; spec the post-upgrade shape."** Almost all of it is feasible once `git.cluster.mirtuell.net` runs a current Forgejo. Confirm against the upgrade target's `/swagger.json` (currently auth-gated; fetch with a token) before building.
2. **Adjust the design for upstream reality**, even post-upgrade:
   - Logs → **run-level is primary** (Forgejo-native `runs/{id}/logs`, which Gitea lacks); `GetActionRunLogs` stays run-scoped — no need to iterate jobs. Job-level `actions/jobs/{id}/logs` is the per-job/per-step drill-down only.
   - Cross-scope → **admin** endpoints (`/admin/actions/runs|jobs`), not org/user.
   - Cancel-run → **available in v16.0** (`POST runs/{id}/cancel` returned 401 token-required = route registered); resolves part of #47 post-upgrade. Still absent on 15.0.3 — degrade gracefully à la #67 until then.
3. **Handle the id-vs-run-number split** in every new method: resolve the displayed run-number to the internal id (list-and-match), or accept that `runs/{id}` paths need the internal id.
4. **Graceful degradation now:** the CLI can detect these as 404-route-missing and surface a clear "unsupported on this server version (15.0.3); needs Forgejo ≥ <target>" message rather than a raw 404 — same pattern as #67 (user-action-secrets).

## Evidence links

- Gitea Actions API (current): https://go-gitea-gitea.mintlify.app/api/actions
- gitea issue #35176 (confirms `actions/jobs/{job_id}/logs` exists; requests per-step): https://github.com/go-gitea/gitea/issues/35176
- GitHub workflow-runs API (rerun/cancel/logs reference): https://docs.github.com/en/rest/actions/workflow-runs

## Version pinning (resolved)

- **Unlock version: Forgejo v16.0** (released 16 July 2026). Our instance is **15.0.3** (only runs list/get, runners, secrets, variables, dispatch). 15.0.3 → 16.0 is one major version — read v16.0 breaking changes (mirrors/SSRF: `http.followRedirects=false`, renamed/transferred remote-repo mirrors now error; container `REVERSE_PROXY_TRUSTED_PROXIES` no longer `*`; EXIF avatar stripping removed) and **back up first** per the upgrade guide. Test instance: https://v16.next.forgejo.org/.
- Sources: v16.0 blog https://forgejo.org/2026-07-release-v16-0 · release notes https://codeberg.org/forgejo/forgejo/src/branch/forgejo/release-notes-published/16.0.0.md · route proof = live probe of codeberg.org (16.0.0-dev), 2026-07-23.
- Still to confirm post-upgrade: exact latest v16.0.x patch; artifact `GET …/{id}` and run `DELETE` behavior vs the Gitea docs.
- **CURRENT BLOCKER (2026-07-23):** the instance is deployed via the **forgejo-helm** chart (https://code.forgejo.org/forgejo-helm/forgejo-helm), and the latest chart does not yet expose Forgejo v16.0. So the upgrade — and therefore #58 — is gated on the **chart** being updated, not on Forgejo. Watch the chart's `image.tag` / `appVersion` and its releases for v16 support before attempting.
