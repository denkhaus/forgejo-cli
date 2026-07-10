
- forgejo-sdk: `../forgejo-sdk`
- repo on forgejo: `denkhaus/forgejo-cli`
- use `just` lifecycle targets from the given `justfile`

## Lifecycle targets (`justfile`)

- `just build` — build and install the CLI to `GOBIN`
- `just test` / `just test-unit` — run unit tests (`go test -short ./...`)
- `just test-integration` — run integration tests against a live Forgejo instance (build tag `integration`)
- `just mocks` — regenerate gomock mocks (`go generate ./internal/mocks/...`). **Run this after every change to `internal/shared/interface.go` (ForgejoService) or `internal/output/service.go` (OutputService).**
- `just cover` — print per-package coverage summary
- `just lint` / `just vet` / `just check` — lint, vet, and the combined gate (lint + vet + test)

## Conventions

- **Service-interface-first loop**: every feature = add a method to `ForgejoService` (`internal/shared/interface.go`) → implement on `forgejoImpl` (`internal/forgejo/service.go`) → `just mocks` → add a command in `commands/<group>` → test.
- **Mocks**: all test mocks are generated with `go.uber.org/mock` via `internal/mocks/generate.go`. **No hand-written mocks.**
- **Output**: default JSON (LLM-friendly); `--output` supports `json|table|plain|csv|markdown|yaml|minimal` with `--fields` and `--color auto|always|never` on list commands. `OUTPUT_FORMAT` sets the default format.
- **Shared package**: reusable flags, parsing, pagination, bulk, output helpers, and error suggestions live in `internal/shared`. Commands stay thin.
- **Test files** are named after their source file (`abc.go` → `abc_test.go`).

## Command surface

Top-level: `login`, `logout`, `status`, `config {show,test}`, `version`, `completion` (built-in).
Groups: `issue`, `pr`, `repo`, `branch`, `milestone`, `release`, `org`, `wiki`, `user`, `block`, `admin`, `actions`.

# Guidelines

You must adhere to the following guidlines strictly:

- programming guideline: `/home/denkhaus/dev/kb/guides/guide.golang.programming.md`
- testing guideline: `/home/denkhaus/dev/kb/guides/guide.golang.testing.md`
- dependency guideline: `/home/denkhaus/dev/kb/guides/guide.golang.di.md`
- config guideline: `/home/denkhaus/dev/kb/guides/guide.golang.config.md`
- logging guideline: `/home/denkhaus/dev/kb/guides/guide.golang.logging.md`
- manage reusable components in a `shared` package
