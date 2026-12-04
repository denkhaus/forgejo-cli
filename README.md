# forgejo-cli

A smart CLI for [Forgejo](https://forgejo.org), built to be **token-efficient for LLM applications**: JSON output by default, server-side filtering, and human-readable table/plain output when a person is at the terminal. It is **dogfooded** — this project's own issues and pull requests are worked through `forgejo` itself.

## Features

- **JSON-first output** — every command emits structured JSON by default, ready to pipe into an LLM or `jq`. Override with `--output` (`json|table|plain|csv|markdown|yaml|minimal`) and trim columns with `--fields`. Set a session-wide default with the `OUTPUT_FORMAT` environment variable.
- **Server-side filtering** — `--search`, `--author`, `--state`, `--has-label`/`--missing-label`, and `--all` (fetch every page) keep payloads small.
- **Broad command surface** — `issue`, `pr`, `repo`, `branch`, `milestone`, `release`, `org`, `wiki`, `user`, `block`, `admin`, `actions`, plus `login`, `logout`, `status`, `config`, and `version`.
- **Bulk operations** with `--dry-run` previews; atomic label transitions; dependency graphs.

## Install

Requires Go 1.25+ and (optionally) [`just`](https://github.com/casey/just).

```sh
# Build + install to $GOBIN
just go build

# Or install directly:
go install github.com/denkhaus/forgejo-cli/cmd/forgejo@latest
```

Then authenticate and verify:

```sh
forgejo login     # interactive: server URL + token
forgejo status    # confirm the connection
```

## Quick start

```sh
# Issues
forgejo issue list --all -o table
forgejo issue list --all -o plain --fields num,title,state,author
forgejo issue list --author alice --all
forgejo issue view 123 --with-comments
forgejo issue create --title "Bug in login" --body "Steps to repro…" --label bug

# Pull requests
forgejo pr list --all -o table
forgejo pr list --mergeable --all
forgejo pr view 456 --with-files
forgejo pr merge 456 --squash --delete-branch

# Repos, branches, releases, orgs…
forgejo repo search "keyword"
forgejo branch protect main
forgejo release list
forgejo org members my-org

# Actions (repository scope)
forgejo actions runs list
forgejo actions runs view 42
forgejo actions dispatch deploy.yml --ref main --input env=prod
```

## Development

The module-mode [`justfile`](./justfile) (domain modules under `just/`) defines the lifecycle recipes — invoked as `just <module> <recipe>`; `just` lists them all:

| Recipe | What it does |
|---|---|
| `just go build` | build + install the CLI to `$GOBIN` |
| `just go unit-tests` (`just go`) | `go test -short ./...` |
| `just forgejo` | full suite against a fresh ephemeral Forgejo via docker compose (`just forgejo up` / `provision` / `test` / `down` for the iterative loop) |
| `just lint vet` / `just lint go` / `just lint fmt-check` | `go vet`, `golangci-lint`, non-mutating `gofmt` check |
| `just lint` | lint-nu over every `scripts/*.nu` |
| `just lint check` | lint + vet + unit tests |
| `just lint check-fast` | vet + fmt-check (the pre-commit fast gate) |
| `just go mocks` | regenerate gomock mocks |
| `just go cover` | per-package coverage summary |
| `just secrets` | betterleaks over staged changes (pre-commit secrets gate) |
| `just bootstrap` | toolchain enforcement gate: installs mise (if missing), resolves every tool, installs git hooks |

### Local git hooks (lefthook)

Local hooks give fast feedback before you push. **CI is the authoritative, non-bypassable quality gate** (#63); the hooks exist only for early local signal — `--no-verify` bypasses them but never CI.

```sh
just bootstrap                                       # installs hooks (idempotent, mise-managed)
```

- **pre-commit** → `just lint check-fast` (vet + gofmt check) · `just secrets` (betterleaks over staged changes) · `just lint` (lint-nu)
- **pre-push** → `just lint go` (golangci-lint) + `just go unit-tests`
- Escape hatch: `git commit --no-verify` / `git push --no-verify`

### Conventions

- **Service-interface-first loop**: add a method to `ForgejoService` (`internal/shared/interface.go`) → implement on `forgejoImpl` (`internal/forgejo/service.go`) → `just go mocks` → add a command in `commands/<group>` → test.
- **Mocks** are generated with `go.uber.org/mock` (`internal/mocks/`); no hand-written mocks.
- **Shared package** (`internal/shared`): reusable flags, parsing, pagination, bulk, and output helpers — commands stay thin.
- **Output** defaults to JSON; list commands support `--fields` and `--color auto|always|never`.

## Further reading

- [`AGENTS.md`](./AGENTS.md) — engineering conventions and the agent-facing command surface.
- [`CONTEXT.md`](./CONTEXT.md) — domain context and ubiquitous language.
- [`docs/adr/`](./docs/adr/) — architecture decision records.
- [`docs/agents/`](./docs/agents) — issue-tracker workflow, triage labels, and domain-docs conventions.
