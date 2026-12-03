# Lint module — static checks every project artifact must pass. lint-nu gates
# every .nu script under scripts/ (parse errors, regex groups and prose parens
# inside interpolated strings, NUL bytes, deprecated commands); pre-commit runs
# the same script on every commit. Grow this module as new linters arrive.
#
# Module recipes run with cwd = this module's directory (just/); each recipe
# `cd`s to justfile_directory() first. See the root justfile header for the
# recipe-doc convention.

ROOT := justfile_directory()

# Five layers, every finding names its fix. The script lints itself and
# scripts/bootstrap.nu, so green proves both that the scripts parse and that
# the gate works.
#
# Lint every .nu script under scripts/ (parse errors, interpolated-string traps, NUL bytes, deprecated commands).
default:
    @cd {{ ROOT }} && nu scripts/lint-nu.nu

# golangci-lint run — the same lint CI runs as the authoritative gate.
go:
    @cd {{ ROOT }} && golangci-lint run

# go vet over all packages.
vet:
    @cd {{ ROOT }} && go vet ./...

# Non-mutating gofmt gate — fails if any Go file is not gofmt-formatted.
fmt-check:
    @cd {{ ROOT }} && test -z "$(gofmt -l $(find . -type f -name '*.go' -not -path '*/.*/*'))"

# Fast, non-mutating pre-commit gate (vet + fmt-check).
check-fast: vet fmt-check

# The full pre-push quality gate: golangci-lint + vet + unit tests.
check:
    @cd {{ ROOT }} && just lint go
    @cd {{ ROOT }} && just lint vet
    @cd {{ ROOT }} && just go unit-tests
