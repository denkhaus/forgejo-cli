---
tags: [actions, methodology, decisions]
---

# Verify Forgejo endpoints by live probe, not Gitea-swagger parity

## Context

Forgejo is a soft fork of Gitea, and the Actions API code is largely shared between the two projects. This led to an implicit assumption that **Gitea Actions API paths are available in Forgejo** — but this assumption is **false**.

**Issue #119** demonstrated this failure mode:

1. Research doc `forgejo-run-lifecycle-artifacts-api.md` assessed rerun as **"Feasible (raw HTTP)"** based on **Gitea 1.27.0+dev swagger**
2. Implementation proceeded against the deployed Forgejo 15.0.3 instance
3. **Live probing returned plain-404** — the route is not registered in Forgejo's router
4. **The route is absent even at Forgejo v16.0** — this is a **fork divergence**, not a version lag

**Result:** Issue #119 was parked as upstream-blocked (ADR 0010), but the *methodology gap* that enabled the false assumption was never closed.

## Decision

**Forgejo Actions API availability MUST be verified by live probe against the target Forgejo version. Gitea-swagger-derived paths are starting evidence only, NOT a parity guarantee.**

### Requirements

1. **Live probe before implementation**
   - Before implementing any Actions API capability, probe the endpoint against the target Forgejo version
   - Use authenticated requests with a real token (status codes only; no state mutation)
   - Document the probe method and discriminators in the research doc

2. **Use the two-404 discriminator**
   - Forgejo's router (chi) returns **two distinct 404s**:
     - **JSON `{"message":"resource does not exist"}`** → Route is registered; resource not found
     - **Plain-text `404 page not found`** → Route is **not registered** in the router
   - This discriminates "wrong id" from "route doesn't exist"

3. **Document methodology explicitly**
   - Research docs MUST include:
     - Probe method (authenticated live probe vs. swagger vs. source-read)
     - Forgejo version tested against (e.g., "15.0.3+gitea-1.22.0")
     - Discriminators used (e.g., "two-404 discriminator", "405 Method Not Allowed")
   - Avoid phrases like "exposes the same paths" or "Forgejo API supports" without live verification

4. **Gitea docs/source are starting evidence, not proof**
   - Gitea swagger, issues, and docs are valid **starting points** for research
   - They are **NOT sufficient** to assume Forgejo availability
   - Live verification is REQUIRED before implementation

### Consequences

**Positive:**
- Eliminates false-parity implementation attempts (like #119)
- Creates a verifiable, live-tested foundation for Actions features
- Prevents wasted implementation effort on unavailable endpoints

**Negative:**
- Adds a probe step to the research process (~5-10 minutes per endpoint)
- Requires access to a live Forgejo instance (but we have one at `git.cluster.mirtuell.net`)

**Neutral:**
- No change to implementation patterns — only to research methodology

## Rationale

**Why fork divergences exist:**
- Forgejo maintains independence from Gitea's roadmap
- Actions features are not priority-parity areas for Forgejo (runner management is)
- Some Gitea-only features (rerun, workflows listing) may never ship in Forgejo

**Why live probing is necessary:**
- Swagger specs and docs reflect Gitea, not Forgejo
- Source-reading the `forgejo` branch is error-prone (rapid development, version drift)
- Only a live probe against the target version gives definitive evidence

**Why ADR is appropriate:**
- This is a **methodology decision** that affects all future Actions API work
- ADRs are the durable decision record that future contributors check
- The rule is simple, testable, and enforceable via review

## Related Decisions

- **ADR 0010:** Park actions rerun (#119) as upstream-blocked (the failure that prompted this ADR)
- **`forgejo-actions-api-matrix.md`:** Consolidated live-verified API availability matrix

## Examples

### Correct methodology (live probe)

**Research doc:**
```markdown
## Verification (2026-08-02)

Probed the live instance's API with a real token (status codes only; no state mutated).

**Discriminator:** Forgejo's router returns plain-text `404 page not found` for unregistered routes.

**Candidate API routes:**
- `POST /repos/{owner}/{repo}/actions/runs/{run}/rerun` → plain-404 (not registered)
- `GET /repos/{owner}/{repo}/actions/runs/{id}` → 200 (registered, working)
```

### Incorrect methodology (swagger-only)

**Research doc (WRONG):**
```markdown
## Sources of evidence

| Source | What it is | Authority |
|---|---|---|---|
| `https://gitea.com/swagger.v1.json` | Live OpenAPI spec | **Primary** — exact paths, methods |

Forgejo is a soft fork of Gitea and tracks the Gitea REST API closely; the Actions API code is largely shared — so a current Forgejo instance exposes *most* of the same paths.
```

**Problems:**
- "Primary" authority is Gitea swagger, NOT live Forgejo probe
- "exposes most of the same paths" is an unverified assumption
- No discriminator, no Forgejo version tested, no methodology section

## Implementation Status

- **ADR 0011:** Created (2026-08-02)
- **Consolidated matrix:** Created (`forgejo-actions-api-matrix.md`)
- **Documentation corrections:** Applied to research docs and prototype docs
- **Mulch record:** Created (convention: live-probe methodology for Forgejo APIs)
