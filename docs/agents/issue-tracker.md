# Issue tracker: Forgejo

> **Division of labor with seeds:** Forgejo Issues (this document) are the
> **canonical** tracker — durable, public work items, bug reports, feature
> requests, triage labels, PR references. **Seeds** (`.seeds/`, see the
> AGENTS.md seeds section) are the **local, session-scoped** layer: handovers
> between sessions/machines, agent task queues, plans and working notes that
> travel git-natively with the clone. Promote a seed to a Forgejo issue when
> it matures into durable work.

Issues and PRDs for this repo live as **Forgejo issues** on our self-hosted instance. We **dogfood**: this repo *is* the `forgejo` CLI, so every command below is this project's own binary, run against our own server.

- **Instance host**: `git.cluster.mirtuell.net` (run `forgejo config show` to see the configured URL/scheme)
- **Repo** (owner/repo): `denkhaus/forgejo-cli`

> **The commands below are verified against the current source** (`commands/issue/*.go`, urfave/cli v3). When the CLI changes, update this file. Do **not** copy syntax from the `forgejo-cli` skill doc — it lags the code (e.g. it shows a flat `forgejo issue deps <num>` and `forgejo issue comment <num> --body`, both of which are wrong today).

## One-time setup

Unlike `gh`, the `forgejo` binary does **not** infer the repo from `git remote`. State it explicitly with `--repo owner/repo`, or set it once per shell:

```bash
export FORGEJO_REPO=denkhaus/forgejo-cli
```

Authenticate once (credentials are persisted):

```bash
forgejo login --url https://git.cluster.mirtuell.net --token <token>
forgejo config test   # verify URL + token resolve
```

Build and install the binary from this repo with `just go build`.

## Conventions

Every issue command accepts `--repo owner/repo` (or reads `FORGEJO_REPO`). Default output is JSON; prefer `-o table` or `-o plain --fields num,title` for human- and token-efficient reads. Add `--no-hints` (global, before the subcommand) to suppress hint output.

- **Create an issue**: `forgejo issue create --title "..." --body "..." --label needs-triage` (`--assignee <user>` and `--interactive` optional). For multi-line bodies use a heredoc: `--body "$(cat <<'EOF' ... EOF)"`.
- **Read an issue**: `forgejo issue view <number> --with-comments --with-deps`.
- **List issues**: `forgejo issue list --all -o table` with `--state open|closed|all` (default `open`), `--label`, `--has-label`, `--missing-label`, `--author`, `--search`, `--no-blockers`, `--limit`/`--page`. **Always pass `--all`** — the default page size is 5.
- **Comment on an issue**: `forgejo issue comment add <number> --body "..."` (delete with `forgejo issue comment rm <comment-id>`).
- **Apply / remove labels**: `forgejo issue label <number> --add "needs-info,ready-for-agent"` / `--remove needs-triage` / `--set "a,b"`; atomic transition with `--from needs-triage --to ready-for-agent`. Operates on multiple issues at once via positional args: `forgejo issue label 12 13 --add bug`. Flag rules (#160): `--from` and `--to` belong together (either one alone exits 1) and may carry extra `--add`/`--remove` labels in the same call. The call exits 1 when `--add` names the `--from` label, when `--remove` names the `--to` label, or when `--set` is combined with any other action flag. A transition exits 1 and changes nothing unless the `--from` label is on every given issue.
- **Assign (claim)**: `forgejo issue assignees <number> --add <username>` (`--set` / `--remove` also available; there is **no `@me`** — pass the real username).
- **Close / reopen**: `forgejo issue close <number>` / `forgejo issue reopen <number>`.

## Pull requests as a triage surface

**PRs as a request surface: no.** _(Set to `yes` if this repo starts treating external PRs as feature requests; `/triage` reads this flag.)_

When set to `yes`, PRs run through the same labels and states as issues, using the `forgejo pr` equivalents (`forgejo pr list`, `forgejo pr view`, `forgejo pr label`, `forgejo pr comment add`, `forgejo pr close`).

Forgejo shares one number space across issues and PRs, so a bare `#42` may be either — resolve with `forgejo pr view 42` and fall back to `forgejo issue view 42`.

## When a skill says "publish to the issue tracker"

Create a Forgejo issue: `forgejo issue create --title "..." --body "..." --label needs-triage`.

## When a skill says "fetch the relevant ticket"

`forgejo issue view <number> --with-comments --with-deps`.

## Wayfinding operations

Used by `/wayfinder`. The **map** is a single issue with **child** issues as tickets. Forgejo's native primitive is **issue dependencies**, exposed by the `forgejo issue deps` group (`view` / `add` / `remove` / `clear`).

- **Map**: a single issue labelled `wayfinder:map`, holding the Notes / Decisions-so-far / Fog body. `forgejo issue create --title "Map: ..." --label wayfinder:map`.
- **Child ticket**: an issue linked to the map by a `Part of #<map>` line at the top of its body. **Do not** create a dependency edge to the map — `A depends-on B` means A is *blocked* until B closes, so a child depending on the (always-open) map could never be closed. Labels: `wayfinder:<type>` (`research`/`prototype`/`grilling`/`task`). Once claimed, the ticket is assigned to the driving dev.
- **Blocking** (sibling tickets only): Forgejo **native issue dependencies** — the canonical, UI-visible representation. `forgejo issue deps add <blocked> --depends-on <blocker>` means the first issue cannot be closed until the blocker is. View with `forgejo issue deps view <n> --deep` (returns `blocked_by` + `blocking`, each with state). A ticket is unblocked when every `blocked_by` dependency is closed. Use this only for real blocker relationships between tickets — never to model the map↔child parent link.
- **Frontier query**: `forgejo issue ready` returns `{ready:[…], blocked:[…]}` directly — open issues with no open blockers. Narrow further with `forgejo issue list --has-label wayfinder:task --state open --all --no-blockers`, then drop any with an assignee; first in map order wins.
- **Claim**: `forgejo issue assignees <n> --add <username>` — the session's first write.
- **Resolve**: `forgejo issue comment add <n> --body "<answer>"`, then `forgejo issue close <n>` (this **fails with "cannot close … still has open dependencies"** if the issue has open blockers — clear/resolve them first), then append a context pointer to the map's Decisions-so-far.
