# Keep goconst for production code; exclude tests

The #63 CI-parity audit found `just lint` (`golangci-lint run`) red: goconst
flags 166 unique strings across 442 sites. The failure was masked by CI's
separate 3 s infra failures, so goconst has effectively been off-enforcement
and hardcoded strings accumulated — including JSON field keys the maintainers
already marked `//nolint:goconst` in `internal/output/`, signalling wanted
deduplication.

Decision (2026-07-19, **revised 2026-07-20**): keep goconst for **production
code** and centralise the genuinely-shared vocabulary:

- **Command/subcommand names** (the CLI surface: `view`, `list`, `create`,
  `close`, `review`, `mirror-sync`, …) → `internal/constants/commands.go`.
  Subcommand `Name:` fields reference these constants codebase-wide.
- **Flag names** (`--limit`, `--add`, `--body`, …) and **`ArgsUsage`**/**command
  `Aliases`** → **literals**, in-package. These are legitimately repeated CLI
  vocabulary co-located with their definition; constantising them added churn
  without value. They are exempt from goconst via `source`-regex exclusion rules
  on `Name:`/`ArgsUsage:`/`Aliases:` lines.
- **Output field keys/headers** (`num`, `title`, `state`, …) →
  `internal/output/fields.go` (`Field*`/`Header*`), used in output row builders.
- **State values + cross-cutting idents** (`StateOpen`/`StateClosed`,
  `Comment`, `List`, `Main`, `View`) → `internal/constants`.

`_test.go` files are excluded from goconst (tests keep readable literals). The
existing `internal/output/` `//nolint:goconst` markers are retired by real
deduplication. `//nolint:goconst` is reserved for rare one-offs (currently
none). Outcome: green `just lint`, one coherent home per vocabulary category.

The original 2026-07-19 decision extracted test-local fixture constants and
per-package command-name constants; both were reverted as churny/inconsistent.

## Considered

- **Disable goconst** — eliminates the noise but loses production enforcement,
  so the string duplication rots further and the field-key nolint markers stay.
- **Tune `min-occurrences`** — moves the threshold but admits borderline-noise
  constants into production and does not target the real problem (test bulk).
- **Extract constants everywhere incl. tests** (original 2026-07-19 choice) —
  real deduplication, but the test-fixture half added 150 constants of churn
  without value and, executed in one shot, yielded inconsistent placement.
- **Extract prod constants + exclude `_test.go` from goconst (chosen, revised)**
  — keeps the high-value, consistent production core; leaves tests as readable
  literals; retires the existing nolint markers; centralises prod constants
  per the existing `internal/constants/` precedent (`StateOpen`/`StateClosed`).

## Revert

Triggered by a future decision to change the linting strategy: drop the
extracted const blocks, regenerate the site catalog, and re-evaluate against
the options above. (The catalog generator was `scripts/gen_goconst_catalog.py`;
removed when `scripts/` went Nushell-only in #104 — recoverable at commit
`9bd0615`.) Scope boundary: this decision does not fix the CI runner (#63's
infra half) — that is tracked separately.
