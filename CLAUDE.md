- forgejo-sdk: `../forgejo-sdk`
- repo on forgejo: `denkhaus/forgejo-cli`
- use `just` lifecycle targets from the given `justfile`

## Lifecycle targets (`justfile`)

- `just build` — build and install the CLI to `GOBIN`
- `just test` / `just test-unit` — run unit tests (`go test -short ./...`)
- `just test-integration` — run the full integration suite against a **fresh ephemeral Forgejo** in docker compose (one-shot: `forgejo-up → forgejo-provision → forgejo-test → forgejo-down`). Run the steps individually for an iterative loop: `just forgejo-up` → `just forgejo-provision` → repeat `just forgejo-test` → `just forgejo-down`. Override the host port with `FORGEJO_PORT`. (Build tag `integration`; the harness builds the binary itself.)
- `just mocks` — regenerate gomock mocks (`go generate ./internal/mocks/...`). **Run this after every change to `internal/shared/interface.go` (ForgejoService) or `internal/output/service.go` (OutputService).**
- `just cover` — print per-package coverage summary
- `just lint` / `just vet` / `just check` — lint, vet, and the combined gate (lint + vet + test)
- `just hooks-install` — install/refresh local git hooks (lefthook): pre-commit fast gate + pre-push unit tests

## Local git hooks (lefthook)

Local hooks give fast feedback before you push; **CI is the authoritative, non-bypassable gate** (#63 audits parity).

1. Install lefthook once: `go install github.com/evilmartians/lefthook@latest`
2. `just hooks-install` (idempotent — re-run after pulling hook changes).
3. What runs:
   - **pre-commit** (`just check-fast`): `go vet` + non-mutating `gofmt` check over staged Go files. Fast; never rewrites files.
   - **pre-push** (`just test-unit`): `go test -short ./...`. Blocks the push on failure.
4. Escape hatch: `git commit --no-verify` / `git push --no-verify`.

## Conventions

- **Service-interface-first loop**: every feature = add a method to `ForgejoService` (`internal/shared/interface.go`) → implement on `forgejoImpl` (`internal/forgejo/service.go`) → `just mocks` → add a command in `commands/<group>` → test.
- **Mocks**: all test mocks are generated with `go.uber.org/mock` via `internal/mocks/generate.go`. **No hand-written mocks.**
- **Output**: default JSON (LLM-friendly); `--output` supports `json|table|plain|csv|markdown|yaml|minimal` with `--fields` and `--color auto|always|never` on list commands. `OUTPUT_FORMAT` sets the default format.
- **Shared package**: reusable flags, parsing, pagination, bulk, output helpers, and error suggestions live in `internal/shared`. Commands stay thin.
- **Test files** are named after their source file (`abc.go` → `abc_test.go`).

## Command surface

Top-level: `login`, `logout`, `status`, `config {show,test}`, `version`, `completion` (built-in).
Groups: `issue`, `pr`, `repo`, `branch`, `milestone`, `release`, `org`, `wiki`, `user`, `block`, `admin`, `actions`.

## Agent skills

### Issue tracker

Issues live in this repo's Forgejo Issues at `git.cluster.mirtuell.net/denkhaus/forgejo-cli`, worked via our own `forgejo` CLI (dogfooded). See `docs/agents/issue-tracker.md`.

### Triage labels

Default canonical labels, each equal to its role name (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `CONTEXT.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.

# Guidelines

You must adhere to the following guidlines strictly:

- programming guideline: `/home/denkhaus/dev/kb/guides/guide.golang.programming.md`
- testing guideline: `/home/denkhaus/dev/kb/guides/guide.golang.testing.md`
- dependency guideline: `/home/denkhaus/dev/kb/guides/guide.golang.di.md`
- config guideline: `/home/denkhaus/dev/kb/guides/guide.golang.config.md`
- logging guideline: `/home/denkhaus/dev/kb/guides/guide.golang.logging.md`
- manage reusable components in a `shared` package
