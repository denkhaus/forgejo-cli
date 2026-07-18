# Hide user-scope action secret commands until Forgejo exposes the route

Forgejo 15.0.3 returns `404` for `GET /user/actions/secrets`, so the
`user actions secret-list|secret-set|secret-delete` commands — faithful SDK
wrappers added in #57 — always fail against the only supported server version
(the live instance, pinned in `docker/forgejo/docker-compose.yml`). The gap is
upstream (#67), not an SDK or CLI bug. We keep the commands wired but set
`Hidden: true` and guard each action to exit with a clear "unsupported on this
Forgejo" message instead of issuing the SDK call that 404s, so any
documented-syntax invocation (agent skill, audit doc, shell history) gets an
explained failure rather than a raw 404. Org- and repo-scope secrets are
unaffected; only the user scope lacks the route.

## Considered

- **Remove the commands** — cleanest today, but discards faithful, working code
  and breaks the #45 symmetry (org-scope `secret-*` stays visible).
- **Leave as-is / wait** — preserves the raw 404 on the supported version: the
  confusing failure that prompted this.
- **Hide + guard (chosen)** — removes the commands from `--help` and makes any
  residual invocation explain itself, while keeping the code, the
  `ForgejoService` methods, the mocks, and the `do*`-helpers as a one-line
  revert scaffold.

## Revert

Tracker-driven via #67: when Forgejo registers `/user/actions/secrets`, drop
`Hidden: true` and `errUserActionSecretsUnsupported` and restore the three
action bodies (re-add `Required: true` on `secret-set --data`). The integration
test `TestUserActions` already has a dormant secrets block that can serve as a
canary.
