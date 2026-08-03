---
tags: [actions, upstream, decisions]
---

# Park actions rerun (#119) as upstream-blocked — Forgejo carries no rerun API route

## Context

Issue **#119** (graduated from decision #47, part of #42) asked for `actions run rerun`
(whole workflow run) and `actions run rerun-job` (single job), implemented as raw HTTP behind
the `ForgejoService` interface — the SDK exposes neither. The endpoints came from the research
doc `docs/research/forgejo-run-lifecycle-artifacts-api.md`, which assessed capabilities **#2a**
(rerun whole run) and **#2b** (rerun single job) as **Feasible (raw HTTP)** against:

- `POST /repos/{owner}/{repo}/actions/runs/{run}/rerun` (#2a)
- `POST /repos/{owner}/{repo}/actions/runs/{run}/jobs/{job_id}/rerun` (#2b)

That doc's **primary** evidence was the **Gitea 1.27.0+dev** swagger, with an explicit caveat to
re-verify against the deployed Forgejo version. The deployed instance is **Forgejo 15.0.3**
(`15.0.3+gitea-1.22.0`) at `git.cluster.mirtuell.net`. A sibling doc,
`docs/research/2026-07-23-actions-api-capabilities.md`, had already probed these routes live on
2026-07-23; this ADR re-confirms that result and records the decision.

## Verification (2026-08-02)

Probed the live instance's API with a real token (status codes only; no state mutated).

**Discriminator.** Forgejo's router (chi) returns **405 Method Not Allowed** for a
wrong-method request on a *registered* route. The known POST-only route
`POST /repos/{owner}/{repo}/actions/workflows/{filename}/dispatches` returns **405** on `GET` —
confirming the discriminator behaves as expected. (The sibling research doc uses an equivalent,
finer-grained discriminator: a router-unregistered route returns the **plain-text**
`404 page not found`, distinct from the JSON `resource does not exist` a registered-but-missing
resource returns.)

**Candidate API routes** (under `/api/v1/repos/{owner}/{repo}/actions/...`):

| Route | `GET` | `POST` | Meaning |
|---|---|---|---|
| `runs/{run}/rerun` | 404 | 404 | **not registered** |
| `runs/{run}/jobs/{job}/rerun` | 404 | 404 | **not registered** |

A 404 (not 405) against the proven discriminator means neither route is registered in the API
router on Forgejo 15.0.3.

**Corresponding web routes** (under `/{owner}/{repo}/actions/...`, no `/api/v1`):

| Route | `GET` | `POST` (with API token) |
|---|---|---|
| `runs/{run}/rerun` | 405 | **303 → `/user/login`** |
| `runs/{run}/jobs/{job}/rerun` | 405 | **303 → `/user/login`** |

The web routes exist (GET 405 = registered POST-only), but a POST carrying an API token —
either as an `Authorization: token …` header or a `?token=` query — is redirected to the login
page. Rerun is therefore **web-UI-only**: it requires an authenticated **session + CSRF token**,
not an API token. The SDK (and this CLI) authenticate with an API token.

**Corroboration.** This re-confirms `docs/research/2026-07-23-actions-api-capabilities.md`,
whose 2026-07-23 live probe of this same instance showed `POST …/runs/{id}/rerun` and
`…/jobs/{jid}/rerun` returning the router's plain-text `404 page not found` (route not
registered) — and, decisively, that the **same routes are plain-404 on Forgejo v16.0-dev**
(codeberg.org). `gitea-mcp` lists rerun as future API work; Gitea 1.22 exposes only
`GET /actions/runs/{run_id}` on the runs surface.

## Root cause

A **Forgejo fork divergence, not a Gitea version lag.** Gitea ships the rerun routes (visible in
the Gitea 1.27.0+dev swagger); **Forgejo does not carry them** — confirmed absent even on
**Forgejo v16.0** (a far newer Gitea base than 1.22), per the sibling research doc's live probe
of codeberg v16.0-dev. Upgrading the instance off gitea-1.22 will therefore **not** unblock
rerun; it requires Forgejo upstream to port the routes from Gitea. The lifecycle research doc's
caveat to re-verify on the target version was the correct guard — and it is what surfaced this.

## Decision (2026-08-02)

**Park #119 as upstream-blocked.** Apply the `blocked` label.

- Do **not** implement a token-based raw-HTTP rerun — there is no API route to call.
- Do **not** add session/CSRF authentication to the CLI to drive the web route — out of scope,
  fragile, and a non-versioned UI contract.
- This replaces #119/#47's intended implement-scope plan with a park-until-upstream decision.

## Revisit when

**Forgejo actually registers the rerun route** — not merely when the instance's Gitea base
advances (v16.0 already lacks it). Re-run the plain-404 / chi-405 probe for
`POST …/actions/runs/{run}/rerun` against the deployed instance; when it reads as registered
(plain-404 → JSON-404, or `GET → 405`), revive #119 against the API endpoint with token auth,
per the original service-interface-first plan. Note the instance upgrade itself is separately
gated on the **forgejo-helm chart** exposing the Forgejo version (see the sibling research doc)
— but even after that upgrade, rerun stays absent until Forgejo ports it.

## Consequences

- CLI capabilities #2a/#2b are unavailable until Forgejo upstream lands them. This joins the
  existing upstream-blocked gap alongside "no run logs" (`mx-b6ab1b`).
- No new auth model is added; the CLI stays token-only.
- #1 (cancel) and #3 (deployment approval) remain out of scope (no API on 15.0.3; cancel is
  route-registered in Forgejo v16.0 per the sibling research doc, but not available here).

## Alternatives considered

- **Web-route rerun via session/CSRF auth.** Rejected — large scope (new auth model beyond the
  API token), fragile (web routes are not a versioned API contract), and high maintenance.
- **Cancel + redispatch as a rerun proxy.** Rejected — semantics differ (rerun reuses the exact
  run context/inputs), and cancel is itself API-absent on this version.

## Update (2026-08-03) — sibling capabilities unblocked; rerun still parked

The v16 events of 2026-08-03 **do not change this decision**, but they unblock
everything *around* it:

- The CLI's SDK is bumped to **v2.4.1-forgejo-16.0.2** (commit `24a39c5`), and the
  live instance `git.cluster.mirtuell.net` is now on **Forgejo v16**.
- The fork now ships the other run-lifecycle surface the CLI was missing —
  `CancelActionRun`, `DeleteActionRun`, `ListActionRunJobs`, run/job logs, and
  artifacts (list/get/download/delete). Those are now CLI-implementable
  (plan: `docs/plans/0001-actions-v16-unblock.md`).
- **Rerun (#2a/#2b) remains parked.** It is a Gitea-only **fork divergence**, not
  a version gate: the routes are plain-404 even on Forgejo v16 (re-confirm with
  the chi-405 / plain-404 discriminator before reviving). The instance upgrade
  does **not** help it; only Forgejo upstream porting the route would.

The "Revisit when" criterion below is therefore unchanged and still authoritative.

## References

- Issue **#119** — actions: rerun workflow run + single job (raw HTTP)
- Decision **#47** / epic **#42** (run-lifecycle capabilities)
- `docs/research/2026-07-23-actions-api-capabilities.md` — prior, decisive probe (15.0.3 +
  v16.0-dev); authoritative source for the Forgejo fork-divergence finding
- `docs/research/forgejo-run-lifecycle-artifacts-api.md` — capability matrix (#2a/#2b), now
  annotated with this result
