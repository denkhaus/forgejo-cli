# Run CI jobs on catthehacker/ubuntu, not docker:27-cli

Both Forgejo Actions runners failed every job with `node: executable file not
found in $PATH` (exit 127, nektos/act #107) at the very first step,
`actions/checkout@v4`. Root cause: the runner's `docker` label pointed at
`docker.io/library/docker:27-cli` — the bare Docker *client* image (Alpine, no
node) — and `.forgejo/workflows/ci.yml` used `runs-on: docker`, so every job ran
inside a node-less container. `checkout`, `setup-go`, and `setup-just` are all
Node JS-actions, so they died before any real work ran. The runner *daemons*
were fine; the **job-container image** was wrong.

Decision (2026-07-20): repoint the runner's labels to
`ghcr.io/catthehacker/ubuntu:act-24.04` and standardise workflows on
`runs-on: ubuntu-latest`. catthehacker/ubuntu is Forgejo's documented
GitHub-runner mimic ("a slightly bigger image… compatible with most actions")
and ships node + docker CLI + git in one image, so a single label serves both
the `checks` job (node for the JS actions) and the `integration` job (docker
CLI for `just test-integration` → `docker compose`). This resolves the
runner-execution half of the #63 CI-parity audit that ADR-0002 explicitly
deferred ("does not fix the CI runner").

## Considered

- **`docker:27-cli` (previous)** — has the docker CLI but no node → dies at
  `checkout`. The failure mode we are fixing.
- **`node:lts` (Forgejo's minimal default)** — fixes `checkout` but ships no
  docker CLI, so the `integration` job's `docker compose` would break later,
  just at a different step.
- **`gitea/runner-images:ubuntu-latest`** — also node+docker+go and viable, but
  not the image Forgejo's own docs recommend; catthehacker is the documented
  GitHub-compatible pick and closest to GitHub-hosted runners.
- **Custom image** — full control over tooling, but adds a build/maintenance
  pipeline; deferred unless the workflow's tooling needs diverge from stock.
- **Per-job `container:` pin in `ci.yml`** — would localise the fix to this repo
  without touching shared runner config, but the root cause is the runner's
  default image; fixing it at the runner repairs every repo at once.

## Revert

Change `runner.labels` in the runner ConfigMap to another image, and/or flip
`runs-on` in `.forgejo/workflows/ci.yml`. Any label whose image lacks node will
fail identically at the first JS action — `docker:27-cli` is the canonical
example to avoid. The DinD-over-TLS plumbing (`DOCKER_HOST` / certs /
`docker_host: "-"`) is unchanged and is how the `integration` job reaches a
docker daemon; if `docker compose` ever fails to connect, verify the job can
reach the DinD sidecar (network mode). Forgejo docs recommend pinning the image
by digest for reproducible jobs — worth doing once the image choice is stable.
