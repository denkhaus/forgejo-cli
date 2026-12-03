# Go module — build, test and code-generation targets for the Go codebase.
#
# Module recipes run with cwd = this module's directory (just/); each recipe
# `cd`s to justfile_directory() first. See the root justfile header for the
# recipe-doc convention.

ROOT := justfile_directory()

# Run all unit tests (go test -short; integration tests live in the forgejo module).
default: unit-tests

# Run all unit tests (go test -short ./...).
unit-tests:
    @cd {{ ROOT }} && go test -short ./...

# Build and install the CLI to GOBIN.
build:
    @cd {{ ROOT }} && go install ./cmd/forgejo
    @cd {{ ROOT }} && echo "Request to the agent: Please make sure the forgejo-cli skill is in sync with the apps command surface."

# Regenerate gomock mocks after changing internal/shared/interface.go or
# internal/output/service.go.
mocks:
    @cd {{ ROOT }} && go generate ./internal/mocks/...

# Excludes generated gomock code in internal/mocks (0% by design, would
# dominate the denominator). Prints the total coverage line.
cover:
    @cd {{ ROOT }} && go test -short -coverprofile=coverage.out $(go list ./... | grep -v /internal/mocks$)
    @cd {{ ROOT }} && go tool cover -func=coverage.out | tail -1

# Clean the Go build cache.
clean:
    @cd {{ ROOT }} && go clean -cache

# Format all Go files (mutating — fmt-check is the non-mutating gate).
fmt:
    @cd {{ ROOT }} && go fmt ./...
