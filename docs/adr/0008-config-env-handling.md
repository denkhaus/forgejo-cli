---
tags: [config, architecture, env, urfave-cli]
---

# Env/config handling: ConfigService (creds, service-pattern) + urfave/cli ValueSources (flags)

## Context

`forgejo-cli` read environment variables in production through three different
paths:

1. the `envconfig`-based `ConfigService` (`internal/config`) — the intended
   channel for grouped, typed config;
2. `urfave/cli` flags with env sources (`Sources: cli.EnvVars(...)`, precedent
   `--repo`/`FORGEJO_REPO` in `internal/shared/repo.go`);
3. ad-hoc `os.Getenv` — `FORGEJO_CONFIG` (added in #95, `internal/config/file.go`)
   and a pre-existing `OUTPUT_FORMAT` read in `internal/output/service.go`, the
   latter bypassing `ConfigService.GetOutputFormat()` that already existed for it.

The KB guideline (`guide.golang.config.md:17`) is explicit: *"Never use
`os.Getenv` in the codebase except in tests. All environment variables must be
handled in the config package or a given cli manager like `urfav/cli/v3`."* Path
(3) is therefore a violation, and the codebase should unify on the two sanctioned
channels.

Two structural facts shape the decision:

- **`urfave/cli` v3.6.2 has no structured file decoder.** It ships
  `cli.File`/`Files`/`Map` ValueSources, but `cli.File` returns the raw file
  content as a single string (`value_source.go:150`) — it does not parse
  YAML/key-value config. The persisted settings file (`forgejo login` writes
  `~/.config/forgejo-cli/config.yaml`) must therefore still be parsed in the
  config package, and `login`/`logout` (write/delete) need a home urfave/cli
  cannot provide (it is read-only).
- **Layering.** `internal/` (`forgejo`, `output`) must not depend on `urfave/cli`.
  The config values it consumes are injected framework-agnostically. Folding
  config entirely into `urfave/cli` — reading `cli.Context` inside `internal/` —
  would couple the service layer to the CLI framework.

## Decision (2026-07-31)

Two sanctioned channels, divided by *when* the value is needed:

- **`ConfigService`** (envconfig, `internal/config`) — the channel for
  **bootstrap/global** values: connection creds (`FORGEJO_URL`/`FORGEJO_TOKEN`)
  and the settings-file lifecycle (`login` writes, `logout` deletes,
  `loadFileConfig` parses YAML). It stays a **service** (interface + DI + mock) —
  deliberately not a plain struct, so it is consistent with the other services and
  not a DI special case. It is **immutable**: constructed once at bootstrap (root
  `Before`, post-cli-parse) with file+env; **no setters**.
- **`urfave/cli` flags with `Sources: cli.EnvVars(...)`** (precedent
  `--repo`/`FORGEJO_REPO`) — the channel for **per-command options**
  (`--output`/`OUTPUT_FORMAT`, `--config`/`FORGEJO_CONFIG`, …). `urfave/cli`
  resolves `flag > env > file`, so the merge for flag-backed settings lives at the
  CLI layer, not on `ConfigService`. `cli.File`/`NewMapSource` may be used where a
  file/map source is appropriate.

The **override/merge capability** lives at `urfave/cli` (ValueSources) for flags
and at construction-injection for any global flag that must influence a
`ConfigService` value — never as runtime mutation on `ConfigService`.

## Consequences / migration

- `os.Getenv` is eliminated from production code. Sites to migrate:
  - `FORGEJO_CONFIG` (`internal/config/file.go`) → a root `--config` flag
    (`Sources: cli.EnvVars("FORGEJO_CONFIG")`) whose resolved value feeds
    `ConfigService` construction (locating the file).
  - `OUTPUT_FORMAT` (`internal/output/service.go`) → `ConfigService.GetOutputFormat()`
    via DI. The per-command `--output` flag continues to override via `SetFormat`
    from the cli context.
- The settings-file parse/write stays in `internal/config`.

## Alternatives considered

- **Fold everything into `urfave/cli`** (read `cli.Context` in `internal/`).
  Rejected: `urfave/cli` cannot parse or write the YAML settings file, and it would
  couple `internal/` to the CLI framework (layering regression).
- **Slim `ConfigService` to a plain `Config` struct** (no interface/mock).
  Rejected: it becomes a DI special case, inconsistent with the service pattern the
  rest of the codebase follows (and the config guide endorses the interface).
- **`ConfigService` with runtime setter methods** ("override anytime"). Rejected: a
  mutable global singleton; the same capability is available without the smell via
  `urfave/cli` ValueSources (flags) + construction-injection.
- **`FORGEJO_CONFIG` via `os.Getenv`** (the #95 shortcut). Rejected: violates guide
  line 17; superseded by the root `--config` flag.

## References

- KB guideline: `guide.golang.config.md:17`.
- Precedent: `internal/shared/repo.go` (`Sources: cli.EnvVars("FORGEJO_REPO")`).
- Mulch convention (agent rule, slimmed): `mx-2e05ce` — "no `os.Getenv` in
  production; env via `urfave/cli` ValueSources or `ConfigService`".
