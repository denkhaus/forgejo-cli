# Justfile for forgejo-cli development
#
# Usage:
#   just build       - Build and install CLI to GOBIN
#   just test        - Run all tests
#   just lint        - Run linter
#   just clean       - Clean Go build cache

# Default: build and install to GOBIN
default: build

# Build and install CLI to GOBIN
build:
    go install ./cmd/forgejo

# Run all tests (excluding integration tests)
test:
    go test -short ./...

# Run unit tests only (shorthand for the default test target)
test-unit:
    go test -short ./...

# Regenerate gomock mocks from service interfaces
mocks:
    go generate ./internal/mocks/...

# Show test coverage per package
cover:
    go test -short -coverprofile=coverage.out ./...
    go tool cover -func=coverage.out | tail -1

# Run integration tests (requires Forgejo instance)
test-integration:
    go test -tags=integration ./tests/integration/...

# Run linter
lint:
    golangci-lint run

# Clean Go build cache
clean:
    go clean -cache

# Format code
fmt:
    go fmt ./...

# Run go vet
vet:
    go vet ./...

# Run all checks (lint, vet, test)
check: lint vet test
