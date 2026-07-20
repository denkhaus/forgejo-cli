# Host network for DinD jobs; direct-download for github.com tools (setup-just incompatible)

ADR-0003 put `node` into the job image, but two further Forgejo-specific gaps
kept CI red. (1) The `integration` job runs `docker compose` and must reach the
runner pod's DinD sidecar at `tcp://localhost:2376`; with the runner default
`container.network: ""` the job lands on a per-job bridge network where
`localhost:2376` is unreachable, so `docker compose` fails with "Cannot connect
to the Docker daemon". (2) `extractions/setup-just@v2` authenticates its
`api.github.com` call through the `GITHUB_TOKEN` **env var**, which Forgejo
injects as the per-job action token and does **not** let workflows override — a
job-level `env: GITHUB_TOKEN:` is silently ignored, the runner's action token
always wins, so setup-just gets "Bad credentials" regardless of the `github-token`
input or a repo-scoped PAT. `setup-just@v4` is worse: it cannot load at all
because its `extractions/setup-crate` composite dependency is absent from the
`data.forgejo.org` action mirror.

Decision (2026-07-20): set `container.network: "host"` in the runner ConfigMap so
job containers share the pod network and reach DinD — and the compose-published
Forgejo port (`127.0.0.1:3000`) — at `localhost`; and install `just` and
`golangci-lint` by pinned direct binary download in `.forgejo/workflows/ci.yml`,
not via their GitHub Actions.

## Considered

- **`container.network: ""` (default)** — job on a per-job bridge; `docker compose`
  inside the job cannot reach DinD at `localhost:2376` → integration job fails.
- **Per-job `DOCKER_HOST` set to the pod IP** — fragile; the pod IP is dynamic.
- **`container.network: "host"` (chosen)** — job shares the pod net; DinD and the
  compose services are reachable at `localhost`. Trade-off: weaker per-job network
  isolation (acceptable for a single-tenant runner).
- **`setup-just@v2` with `github-token` input** — rejected: the input is ignored
  under Forgejo; verified across runs #16–#23 (Bad credentials every time, with
  the secret confirmed injected and the PAT confirmed valid in-run).
- **Job-level `env: GITHUB_TOKEN: ${{ secrets.PAT }}`** — rejected: Forgejo does
  not honor the override; the runner's action token wins (run #23).
- **`setup-just@v4`** — rejected: needs `extractions/setup-crate`, not mirrored by
  Forgejo → clone failure before the action runs.
- **`golangci/golangci-lint-action`** — same `GITHUB_TOKEN`-env class expected;
  direct download avoids it.
- **Pinned direct binary download (chosen)** — no token, no `api.github.com` call,
  works on any runner in any event (push/PR/fork). Trade-off: manual version bumps,
  which are good CI hygiene anyway.

## Revert

Network: set `container.network` back to `""` (or a custom network) in the runner
ConfigMap if per-job isolation becomes a requirement, and give the integration job
Docker access another way (shared network, `services:`, or `host.docker.internal`).
Tool install: swap the download steps for the GitHub Actions once Forgejo either
allows workflows to override `GITHUB_TOKEN` or exposes github.com auth as a runner
setting, AND the actions' composite dependencies are mirrored — until then
`setup-just`/`golangci-lint-action` are unusable here. General guidance for future
github.com-fetching actions: prefer ones that take an explicit `token` **input**
(pass the PAT there); actions that read only the `GITHUB_TOKEN` env var are
incompatible with this Forgejo setup.
