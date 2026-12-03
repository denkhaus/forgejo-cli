- forgejo-sdk: `../forgejo-sdk`
- repo on forgejo: `denkhaus/forgejo-cli`
- use `just` recipes from the module-mode justfile (invoked as `just <module> <recipe>`)

## Lifecycle recipes (module-mode justfile)

The justfile is in module mode: the root `justfile` declares domain modules
under `just/`, every recipe is invoked as `just <module> <recipe>` (run `just`
to list them all). Logic lives in `scripts/*.nu`; recipes stay thin wrappers.

- `just bootstrap` — enforcement gate: installs mise (if missing), provisions the pinned toolset, resolves every binary, installs git hooks (idempotent)
- `just go build` — build and install the CLI to `GOBIN`
- `just go unit-tests` (`just go`) — run unit tests (`go test -short ./...`)
- `just forgejo` — run the full integration suite against a **fresh ephemeral Forgejo** in docker compose (one-shot: `up → provision → test → down`; down always runs). Run the steps individually for an iterative loop: `just forgejo up` → `just forgejo provision` → repeat `just forgejo test` → `just forgejo down`. Override the host port with `FORGEJO_PORT`. (Build tag `integration`; the harness builds the binary itself.)
- `just go mocks` — regenerate gomock mocks (`go generate ./internal/mocks/...`). **Run this after every change to `internal/shared/interface.go` (ForgejoService) or `internal/output/service.go` (OutputService).**
- `just go cover` — print per-package coverage summary
- `just lint go` / `just lint vet` / `just lint check` — golangci-lint, vet, and the combined gate (lint + vet + unit tests)
- `just lint` — lint-nu over every `scripts/*.nu` (also wired into pre-commit)
- `just secrets` — betterleaks over staged changes (pre-commit secrets gate; pinned go.mod `tool`)

## Local git hooks (lefthook)

Local hooks give fast feedback before you push; **CI is the authoritative, non-bypassable gate** (#63 audits parity).

1. Provision the toolchain with one command — `just bootstrap` installs mise
   (if missing), resolves the pinned toolset (versions in `mise.toml`) and
   installs the hooks. betterleaks needs no separate install — it is a pinned
   `go.mod` tool dependency, resolved automatically by `go tool` via
   `just secrets`; bump it with
   `go get -tool github.com/betterleaks/betterleaks@<version>`.
2. `just bootstrap` is idempotent — re-run it after pulling hook changes.
3. What runs:
   - **pre-commit** runs three independent gates:
     - `fast-gate` (`just lint check-fast`): `go vet` + non-mutating `gofmt` check over staged Go files. Fast; never rewrites files.
     - `secrets` (`just secrets`): the pinned betterleaks tool (version fixed in `go.mod`) scans staged changes of any file type and blocks the commit on a finding (redacted).
     - `lint-nu` (`just lint`): lints every `scripts/*.nu` (parse errors, interpolated-string traps, NUL bytes, deprecated commands).
   - **pre-push** runs two independent gates:
     - `lint` (`just lint go`): `golangci-lint run` — the same lint CI runs, so revive / golangci-lint failures surface locally before push (CI remains the authoritative gate).
     - `unit-tests` (`just go unit-tests`): `go test -short ./...`.
       Both block the push on failure.
4. Escape hatch: `git commit --no-verify` / `git push --no-verify`.

## Conventions

- **Service-interface-first loop**: every feature = add a method to `ForgejoService` (`internal/shared/interface.go`) → implement on `forgejoImpl` (`internal/forgejo/service.go`) → `just go mocks` → add a command in `commands/<group>` → test.
- **Mocks**: all test mocks are generated with `go.uber.org/mock` via `internal/mocks/generate.go`. **No hand-written mocks.**
- **Output**: default JSON (LLM-friendly); `--output` supports `json|table|plain|csv|markdown|yaml|minimal` with `--fields` and `--color auto|always|never` on list commands. `OUTPUT_FORMAT` sets the default format.
- **Shared package**: reusable flags, parsing, pagination, bulk, output helpers, and error suggestions live in `internal/shared`. Commands stay thin.
- **Test files** are named after their source file (`abc.go` → `abc_test.go`).
- **Scripts** are Nushell (`.nu`) only — create/use `.nu` scripts, not Python or bash. nushell is pinned via mise (`github:nushell/nushell`) and every `scripts/*.nu` is gated by lint-nu (`just lint`, pre-commit).

## Command surface

Top-level: `login`, `logout`, `status`, `config {show,test}`, `version`, `completion` (built-in).
Groups: `issue`, `pr`, `repo`, `branch`, `milestone`, `release`, `org`, `wiki`, `user`, `block`, `admin`, `actions`.

## Agent skills

### Issue tracker

Issues live in this repo's Forgejo Issues at `git.cluster.mirtuell.net/denkhaus/forgejo-cli`, worked via our own `forgejo` CLI (dogfooded). See `docs/agents/issue-tracker.md`.

**Division of labor with seeds** (both exist — the split is deliberate):
- **Forgejo Issues are canonical**: durable, public work items — bug reports, feature requests, triage labels, anything a PR references (`#<n>`). Triage vocabulary in `docs/agents/triage-labels.md`.
- **Seeds (`.seeds/`) are the local, session-scoped layer**: working-state handovers between sessions/machines, agent task queues, plans and working notes that should not pollute the public tracker. Git-native — the tracker state travels with the clone.
- When a seed matures into durable work, promote it: create a Forgejo issue and reference the seed id in its description.

### Triage labels

Default canonical labels, each equal to its role name (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `CONTEXT.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.

# Guidelines

You must adhere to the following guidelines strictly:

- programming guideline: `/home/denkhaus/dev/kb/guides/guide.golang.programming.md`
- testing guideline: `/home/denkhaus/dev/kb/guides/guide.golang.testing.md`
- dependency guideline: `/home/denkhaus/dev/kb/guides/guide.golang.di.md`
- config guideline: `/home/denkhaus/dev/kb/guides/guide.golang.config.md`
- logging guideline: `/home/denkhaus/dev/kb/guides/guide.golang.logging.md`
- manage reusable components in a `shared` package

<!-- mulch:start -->
## Project Expertise (Mulch)
<!-- mulch-onboard:v0.1.0 -->

This project uses [Mulch](https://github.com/jayminwest/mulch) v0.1.0 for structured expertise management.

**At the start of every session**, run:
```bash
mulch prime
```

Injects project-specific conventions, patterns, decisions, failures, references, and guides into
your context. Run `mulch prime --files src/foo.ts` before editing a file to load only records
relevant to that path (per-file framing, classification age, and confirmation scores included).

For monolith projects where dumping every record wastes context, set
`prime.default_mode: manifest` in `.mulch/mulch.config.yaml` (or pass `--manifest`) to emit a
quick reference + domain index. Agents then scope-load with `mulch prime <domain>` or
`mulch prime --files <path>`.

**Before completing your task**, record insights worth preserving — conventions discovered,
patterns applied, failures encountered, or decisions made:
```bash
mulch record <domain> --type <convention|pattern|failure|decision|reference|guide> --description "..."
```

Evidence auto-populates from git (current commit + changed files). Link explicitly with
`--evidence-seeds <id>` / `--evidence-gh <id>` / `--evidence-linear <id>` / `--evidence-bead <id>`,
`--evidence-commit <sha>`, or `--relates-to <mx-id>`. Upserts of named records merge outcomes
instead of replacing them; validation failures print a copy-paste retry hint with missing fields
pre-filled.

Run `mulch status` for domain health, `mulch doctor` to check record integrity (add `--fix` to strip
broken file anchors), `mulch --help` for the full command list. Write commands use file locking and
atomic writes, so multiple agents can record concurrently. Expertise survives `git worktree`
cleanup — `.mulch/` resolves to the main repo.

`mulch prune` soft-archives stale records to `.mulch/archive/` instead of deleting them; pass
`--hard` for true deletion. Restore an archived record with `mulch restore <id>`. Do not read
`.mulch/archive/` directly — those records are stale by definition. If you need historical
context, run `mulch search --archived <query>`.

### Before You Finish

If you discovered conventions, patterns, decisions, or failures worth preserving during
this session, record them before closing:

```bash
mulch learn                                                                    # see what files changed
mulch record <domain> --type <convention|pattern|failure|decision|reference|guide> --description "..."
mulch sync                                                                     # validate, stage, commit
```

Skip if no insight surfaced. Unrecorded learnings are lost; ritual filler records are also noise.
<!-- mulch:end -->

<!-- seeds:start -->
## Issue Tracking (Seeds)
<!-- seeds-onboard:v0.14.0 -->
<!-- seeds-onboard-schema:7 -->

This project uses [Seeds](https://github.com/denkhaus/seeds) v0.14.0 for git-native issue tracking.

**At the start of every session**, run:
```
seeds prime
```

This injects session context: rules, command reference, and workflows. Pass `--format json|compact|markdown|plain|ids` on any command for agent-friendly output.

**Quick reference:**
- `seeds ready` — Find unblocked work
- `seeds search <query>` — Full-text search across titles + descriptions
- `seeds create --title "..." --type task --priority 2` — Create issue
- `seeds update <id> --status in_progress` — Claim work
- `seeds update <id> --append-description <text>` — Extend a seed's narrative (appends, never replaces)
- `seeds close <id>` — Complete work
- `seeds dep add <id> <depends-on>` — Add dependency between issues
- `seeds sync` — Sync with git (run before pushing)

### Planning
Use `seeds plan` when work is large or ambiguous enough that an LLM benefits from structured decomposition. Submit spawns one child seed per step; `step.blocks` uses forward semantics (step i with `blocks: [j]` means step i blocks step j, and step j gets step i's id in its `blockedBy`).

- `seeds plan templates` — List built-ins (`feature`, `bug`, `refactor`) plus custom templates
- `seeds plan prompt <seed-id>` — Emit a structured prompt the LLM fills
- `seeds plan submit <seed-id> --plan <file>` — Validate + spawn child seeds
- `seeds plan show <pl-id>` — View sections, children, sub-plans
- `seeds plan edit <id> [--name | --section <name> <text> | --step <i> --title/--priority/--type]` — In-place field edits; bumps revision
- `seeds plan outcome <pl-id> --result success|partial|failure` — Record outcome (storage-only)
- `seeds plan review <pl-id> --by <name>` — Record reviewer (informational)

### Before You Finish
1. Close completed issues: `seeds close <id>`
2. File issues for remaining work: `seeds create --title "..."`
3. Sync and push: `seeds sync && git push`
<!-- seeds:end -->
