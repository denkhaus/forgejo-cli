# Justfile for forgejo-cli development
#
# Usage:
#   just build       - Build and install CLI to GOBIN
#   just bootstrap   - Install mise (if missing) + provision the pinned toolset (one-shot onboarding)
#   just tools       - Provision the pinned toolset (go/just/golangci-lint/lefthook) via mise
#   just test        - Run all tests
#   just lint        - Run linter
#   just clean       - Clean Go build cache
#   just fmt-check   - Check formatting without modifying files
#   just check-fast  - Fast non-mutating checks (vet + fmt-check)
#   just hooks-install - Install/refresh lefthook git hooks (pre-commit + pre-push gates)
#   just review-wait <pr> - Block until the review-agent posts its full review on a PR

# Default: build and install to GOBIN
default: build

# Build and install CLI to GOBIN
build:
    @go install ./cmd/forgejo
    @bin="$(go env GOBIN)"; if [ -z "$bin" ]; then bin="$(go env GOPATH)/bin"; fi; ls -la "$bin/forgejo"
    @echo "Request to the agent: Please make sure the forgejo-cli skill is in sync with the apps command surface."

# Versions are pinned in mise.toml — the single source of truth shared with CI.
# Provision the pinned toolset (go/just/golangci-lint/lefthook) via mise.
tools:
    mise install

# Installs mise via mise.run if it isn't on PATH, then provisions the pinned
# toolset (go/just/golangci-lint/lefthook) from mise.toml.
# Prerequisite: `just` itself + `curl`. CI can't use this (chicken-and-egg: it
# needs mise to get just; CI bootstraps mise inline in .forgejo/workflows/ci.yml).
# After running: activate mise in your shell (one-time), then `just hooks-install`.
# Bootstrap the dev toolchain — install mise (if missing) + provision the toolset.
bootstrap:
    #!/usr/bin/env bash
    set -euo pipefail
    if ! command -v mise >/dev/null 2>&1; then
        echo "mise not found on PATH — installing via mise.run..."
        curl -L https://mise.run | sh
        echo
        echo "mise installed to ~/.local/bin/mise."
        echo 'Activate it once: add   eval "$(mise activate zsh)"   to ~/.zshrc (or bash/fish), then restart the shell.'
        mise_bin="$HOME/.local/bin/mise"
    else
        mise_bin=mise
    fi
    "$mise_bin" install
    echo
    echo "Toolset provisioned. Next: just hooks-install"

# Run all tests (excluding integration tests)
test:
    go test -short ./...

# Run unit tests only (shorthand for the default test target)
test-unit:
    go test -short ./...

# Regenerate gomock mocks from service interfaces
mocks:
    go generate ./internal/mocks/...

# Excludes generated gomock code in internal/mocks (0% by design, would dominate the denominator).
# Show test coverage per package.
cover:
    #!/usr/bin/env bash
    go test -short -coverprofile=coverage.out $(go list ./... | grep -v /internal/mocks$)
    go tool cover -func=coverage.out | tail -1

# Start the ephemeral Forgejo integration-test instance (docker compose)
forgejo-up:
    docker compose -f docker/forgejo/docker-compose.yml up -d

# Provision the instance: admin user + ephemeral token -> build/itest.env
forgejo-provision:
    nu docker/forgejo/provision.nu

# Run integration tests against the running instance (sources build/itest.env)
forgejo-test:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ ! -f build/itest.env ]; then
        echo "build/itest.env missing — run 'just forgejo-up && just forgejo-provision' first" >&2
        exit 1
    fi
    set -a; . ./build/itest.env; set +a
    go test -tags=integration ./tests/integration/...

# Stop and wipe the ephemeral instance; remove the env file
forgejo-down:
    docker compose -f docker/forgejo/docker-compose.yml down -v
    rm -f build/itest.env

# Run the full integration suite against a fresh ephemeral Forgejo (up -> provision -> test -> down)
test-integration:
    #!/usr/bin/env bash
    set -euo pipefail
    trap 'just forgejo-down' EXIT
    just forgejo-up
    just forgejo-provision
    just forgejo-test

# Run linter
lint:
    golangci-lint run

# Clean Go build cache
clean:
    go clean -cache

# Format code
fmt:
    go fmt ./...

# Check formatting without modifying files (fails if any Go file is not gofmt-formatted)
fmt-check:
    test -z "$(gofmt -l $(find . -type f -name '*.go' -not -path '*/.*/*'))"

# Run go vet
vet:
    go vet ./...

# Run all checks (lint, vet, test)
check: lint vet test

# Run fast, non-mutating checks (vet + fmt-check) — intended for a pre-commit hook
check-fast: vet fmt-check

# betterleaks is a pinned go.mod tool dependency (no PATH install). First run fetches/builds
# the pinned version into the module cache; subsequent runs are offline.
# Bump with:  go get -tool github.com/betterleaks/betterleaks@<version>
# Scan staged changes for secrets (intended for the pre-commit hook).
leaks-staged:
    #!/usr/bin/env bash
    set -euo pipefail
    # --validation=false makes the no-network guarantee explicit: even if a future
    # betterleaks release flips the default, this hook never sends secrets to live APIs.
    go tool github.com/betterleaks/betterleaks git --staged --validation=false --redact --verbose --no-banner

# Install/refresh lefthook git hooks (idempotent; safe to re-run after pulling hook changes).
# Requires lefthook on PATH — provided by mise (run `just tools` / `mise install`).
hooks-install:
    #!/usr/bin/env bash
    set -euo pipefail
    if ! command -v lefthook >/dev/null 2>&1; then
        echo "lefthook not found on PATH." >&2
        echo "Provision the toolset:  mise install   (or: just tools)" >&2
        exit 1
    fi
    lefthook install

# Print the body of the newest comment on a PR/issue (e.g. the latest review-agent post).
review-show pr:
    @forgejo --no-hints issue comment list {{pr}} -o json 2>/dev/null | jq -r '([.[].id|tonumber]|max) as $m | .[] | select((.id|tonumber)==$m) | (.body // "")'

# Wait for the review-agent to finish and post its full review on a PR, then print it.
#
# The review-agent (review-agent.yml) fires on every PR push. It posts a comment
# immediately as a scaffold (~700-800 bytes: title + an unchecked plan) and EDITS
# that same comment id to the full review (~3-4 KB: verdict + bugs/security/
# conventions/nits) once its Actions run reaches `success` (~2-3 min). This target
# blocks until the newest comment on the PR is "filled in" past REVIEW_MINLEN bytes,
# then prints it to stdout.
#
# Usage:
#   just review-wait 91            # wait for the next review posted after now
#   just review-wait 91 4160       # wait for the first comment after id 4160
#   just review-wait 91 4160 159   # ...and report Actions run #159's status
#
# Params:
#   pr    PR (or issue) number whose comments to watch            [required]
#   base  capture point: "" = newest comment at start (id + len); a number = ignore
#         comments with id <= it. Readiness fires on a newer comment OR the same
#         comment grown (the review-agent edits its scaffold in place).
#   run   optional Actions run number to report status for (find it via
#         `forgejo actions runs list --all`). Readiness still keys off the
#         filled-in comment, which coincides with the run reaching `success`.
#
# Optional env:
#   REVIEW_MINLEN=1500   body length at which a comment counts as a full review
#   REVIEW_POLL=20       seconds between polls
#   REVIEW_TIMEOUT=900   give up after this many seconds (exit 1)
#
# Readiness = a comment newer than `base` (or the same comment grown — the review-agent edits
# its scaffold in place) whose body exceeds REVIEW_MINLEN bytes; prints the review (exit 0) or times out (exit 1).
# Wait for the review-agent's full review on a PR (blocks until posted, then prints it).
review-wait pr base="" run="":
    @nu scripts/review_wait.nu '{{pr}}' '{{base}}' '{{run}}'

# Finds the latest ci.yml run on the PR and waits for a terminal status (no baseline/race).
# Optional env: CI_POLL=20 (seconds), CI_TIMEOUT=900 (max wait).
# Wait for the CI pipeline (ci.yml) on a PR — exit 0 on success, 1 on failure/timeout.
ci-wait pr:
    @nu scripts/ci_wait.nu '{{pr}}'
