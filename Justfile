# Justfile for forgejo-cli development
#
# Usage:
#   just build       - Build and install CLI to GOBIN
#   just test        - Run all tests
#   just lint        - Run linter
#   just clean       - Clean Go build cache
#   just fmt-check   - Check formatting without modifying files
#   just check-fast  - Fast non-mutating checks (vet + fmt-check)
#   just hooks-install - Install/refresh lefthook git hooks (pre-commit + pre-push gates)

# Default: build and install to GOBIN
default: build

# Build and install CLI to GOBIN
build:
    @go install ./cmd/forgejo
    @echo "Request to the agent: Please make sure the forgejo-cli skill is in sync with the apps command surface."

# Run all tests (excluding integration tests)
test:
    go test -short ./...

# Run unit tests only (shorthand for the default test target)
test-unit:
    go test -short ./...

# Regenerate gomock mocks from service interfaces
mocks:
    go generate ./internal/mocks/...

# Show test coverage per package (excludes generated gomock code in internal/mocks,
# which is 0% by design and would otherwise dominate the denominator)
cover:
    #!/usr/bin/env bash
    go test -short -coverprofile=coverage.out $(go list ./... | grep -v /internal/mocks$)
    go tool cover -func=coverage.out | tail -1

# Start the ephemeral Forgejo integration-test instance (docker compose)
forgejo-up:
    docker compose -f docker/forgejo/docker-compose.yml up -d

# Provision the instance: admin user + ephemeral token -> build/itest.env
forgejo-provision:
    bash docker/forgejo/provision.sh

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

# Install/refresh lefthook git hooks (idempotent; safe to re-run after pulling hook changes).
# Requires lefthook on PATH — install it once with:
#   go install github.com/evilmartians/lefthook@latest
hooks-install:
    #!/usr/bin/env bash
    set -euo pipefail
    if ! command -v lefthook >/dev/null 2>&1; then
        echo "lefthook not found on PATH." >&2
        echo "Install it:  go install github.com/evilmartians/lefthook@latest" >&2
        exit 1
    fi
    lefthook install
