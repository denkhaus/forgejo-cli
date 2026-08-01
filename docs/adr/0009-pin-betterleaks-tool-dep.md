---
tags: [tooling, security, hooks, go-mod]
---

# Pin betterleaks via a go.mod `tool` dependency for reproducible secret scanning

## Context

PR #98 added a pre-commit secret-scanning gate using betterleaks, installed via
`go install github.com/betterleaks/betterleaks@latest` and invoked as a PATH binary
(`leaks-staged` in the `Justfile`). For a **security-critical** scanner, `@latest` means rule
coverage and detection behavior drift between machines and over time — two contributors can
get different results on the same diff. This mirrored the existing `lefthook@latest`
convention, so it was not a blocker for #98, but issue #99 filed it to make the version a
conscious, repo-controlled decision rather than an inherited one.

Two structural facts shape the decision:

- **betterleaks publishes semver tags** (v1.0.0 … v1.7.3 as of this writing), so it can be
  pinned to an exact release.
- **The `tool` directive (Go 1.24+)** lets module-defined tools be invoked via `go tool`, with
  the version fixed by the module, not a dev's `GOBIN`. (There is no `go.work` in this repo, so
  `go tool` resolves against the single module with no workspace interaction.) Pinning
  betterleaks v1.7.3 bumps the main module's `go` directive `1.24.0 → 1.25.0` — betterleaks
  v1.7.3 itself declares `go 1.25.0`, and the main module's directive must be `≥` its
  dependencies'. 1.25.0 still satisfies the Go 1.24+ requirement for the `tool` directive.

## Decision (2026-08-01)

Pin betterleaks as a `go.mod` **tool dependency** and invoke it via `go tool`, not a PATH
binary.

- `go get -tool github.com/betterleaks/betterleaks@v1.7.3` adds a
  `tool github.com/betterleaks/betterleaks` directive plus a `require` entry to `go.mod`
  (and the matching `go.sum` lines). The exact release is now repo-controlled.
- `leaks-staged` (`Justfile`) invokes
  `go tool github.com/betterleaks/betterleaks git --staged --validation=false --redact --verbose --no-banner`.
- Bumping is a deliberate `go get -tool github.com/betterleaks/betterleaks@<version>`
  (followed by re-verification).

## Consequences / migration

- The `command -v betterleaks` PATH guard and the `@latest` install hint in `leaks-staged` are
  removed; there is **no separate `go install` step**. The CLAUDE.md hooks section is updated
  accordingly (betterleaks needs no manual install; lefthook still does).
- First run after a fresh clone fetches/builds the pinned betterleaks into the module cache
  (one-time network use); subsequent runs are offline and cached. The *scan itself* never
  exfiltrates secrets — `--validation=false` guarantees that, independent of how the binary is
  fetched.
- **Periodic bump maintenance**: a new betterleaks release requires a deliberate bump. This is
  the accepted trade-off for reproducibility of a security scanner (detection parity matters
  more here than for a hook runner).
- `go get -tool` pulled in betterleaks' transitive dependencies (e.g.
  `golang.org/x/{crypto,net,sys,text}`, `klauspost/compress`) at higher minor versions.
  `go build ./...` and `go vet ./...` remain green.
- **Go floor bump**: the main module's `go` directive rises `1.24.0 → 1.25.0` (forced by
  betterleaks v1.7.3, which declares `go 1.25.0`; the main module must be `≥` its deps).
  Contributors and CI runners need Go ≥ 1.25.0.

## Alternatives considered

- **Pin `@<version>` only in the install hint** (keep the PATH binary). Rejected: it documents
  the intended version but does not enforce it across machines — a dev can still install any
  version. Too weak for a scanner where detection parity matters.
- **Keep `@latest`** (status quo, consistent with `lefthook`). Rejected: the drift problem #99
  exists to fix; a security scanner warrants a stronger guarantee than a hook runner.

## References

- Issue #99 (this); originating review on #98 (comment 4225).
- `Justfile` (`leaks-staged`); `lefthook.yml:15`; `go.mod` (`tool` directive).
- Mulch: `mx-2b06e2` (gitleaks→betterleaks switch), `mx-c8ae2d` (betterleaks-vs-gitleaks
  decision context), `mx-3e944f` (betterleaks `--staged` CLI failure).
