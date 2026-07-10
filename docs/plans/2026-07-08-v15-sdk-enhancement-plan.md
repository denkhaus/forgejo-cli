# Forgejo CLI — v15 SDK Enhancement Plan

**Date:** 2026-07-08
**Author:** Planning session (PRD + SDK v15 + codebase audit)
**SDK target:** `forgejo-sdk/forgejo/v2 v2.3.0-forgejo-15.0.3` (517 `Client` methods)
**Inputs:** `MISSING_FEATURES_PRD.md` (20 features, P0–P3), full SDK v15 survey, CLI current-state audit
**Status:** Ready for prioritization / implementation

---

## 1. Executive Summary

The CLI's `go.mod` now pins the Forgejo **v15.0.3** SDK, which added a large set of
new endpoints (topics, milestones, releases+attachments, org labels, tag protections,
git notes, issue deadlines/attachments/pinning, PR review comments, avatars, activity
feeds, user/org blocks, admin quota/cron/runners, actions secrets/variables/workflows,
wiki, push-mirror/sync-fork, GPG keys + heatmap). The CLI currently exposes only a
slice of this surface.

This plan merges three inputs into one roadmap:

1. **PRD wants** — the 20 features in `MISSING_FEATURES_PRD.md`, phased P0→P3.
2. **SDK v15 offers** — newly available `Client` methods (surveyed via codegraph + grep).
3. **CLI has** — the current command surface, `ForgejoService` interface, and gaps.

The headline finding: **several PRD features are already 80% built** — the service
layer implements `CreateIssueDependency`, `RemoveIssueDependency`,
`DeleteIssueComment`, `UpdatePullRequest`, `ListPRCommits`, `ListPRFiles`,
`ListPRReviews`, but no commands expose them ("phantom methods"). Closing these is
the fastest value in the plan. Beyond the PRD, the v15 SDK enables an entirely new
feature surface (reviews, admin, actions, topics, deadlines, attachments) that this
plan adopts as Phases 5–6.

**Guiding principles** (from project guidelines + audit):

- **Service-interface-first:** every feature = add `ForgejoService` method → implement
  in `internal/forgejo` → regenerate gomock → add command → add tests.
- **Token-efficient output:** default JSON, lean table/plain, `--fields` filtering,
  minimal mode — the CLI is built for LLM consumption; preserve that contract.
- **`shared` package reuse:** flags, parsing, pagination, output, errors live in
  `internal/shared`; commands stay thin.
- **DI via `samber/do/v2`;** config via envconfig + `~/.config/forgejo-cli/config.yaml`.
- **Test discipline:** table-driven unit tests with gomock mocks per command;
  integration tests behind `//go:build integration`.

---

## 2. Current-State Baseline (from audit)

### 2.1 Command surface (exists)

| Group                 | Subcommands                                                                                            |
| --------------------- | ------------------------------------------------------------------------------------------------------ |
| `auth`                | `login`, `logout`                                                                                      |
| `issue` (`i`)         | `list`, `view`, `create`, `update`, `close`, `reopen`, `comment`, `label`, `deps` (view-only), `ready` |
| `pr` (`pull`)         | `list`, `view`, `create`, `merge`, `close`, `comment`, `label`                                         |
| `repo` (`repository`) | `list`, `view`, `create`                                                                               |
| `branch` (`br`)       | `list`, `create`, `delete`                                                                             |
| `version`             | `version`                                                                                              |

### 2.2 Phantom / under-exposed service methods (implemented, no/weak command)

| Method                                            | File                 | Gap                                                                |
| ------------------------------------------------- | -------------------- | ------------------------------------------------------------------ |
| `CreateIssueDependency` / `RemoveIssueDependency` | `forgejo/service.go` | No `issue deps add/remove` (PRD P0-2)                              |
| `DeleteIssueComment`                              | `forgejo/service.go` | No `issue comment delete`                                          |
| `UpdatePullRequest`                               | `forgejo/service.go` | Only used by `pr close`; no `pr update`                            |
| `ListPRCommits` / `ListPRFiles` / `ListPRReviews` | `forgejo/fetcher.go` | Only via `GetPRDetailed`; no standalone `pr commits/files/reviews` |

### 2.3 Output service limits (`internal/output/`)

- Formats: `json` (default), `table`, `plain` only. **No CSV / Markdown / YAML.**
- `--fields` filtering works **only for issues in plain mode**; ignored in table/json; none for PRs.
- `MinimalIssue`/`MinimalPR` helpers exist but are **not wired** to any `--output minimal`.
- `--output`/`--fields` absent on `create/update/close/reopen/comment/label/merge/deps/ready` and on all `repo`/`branch` commands.
- No color/TTY-aware output mode (TTY detection exists in `internal/hint/tty.go` — reusable).

### 2.4 Test coverage holes

- **No tests:** `commands/branch/*`, `commands/auth/*`, `commands/version.go`.
- **Untested:** `issue create/update/close/reopen/comment`; `pr create/close/comment`; `repo create`.
- No `just` target for mock regeneration (run via `go generate ./internal/mocks/`).
- Integration tests (`tests/integration/`, build tag `integration`) require live instance; not in default `just test`.

### 2.5 Build & lifecycle (`Justfile`)

`build`, `test` (`-short`), `test-integration`, `lint`, `clean`, `fmt`, `vet`, `check` (lint+vet+test).
`.golangci.yml` v2: 16 linters; `forbidigo` forbids bare `fmt.Print*` (needs `//nolint`).

---

## 3. SDK v15 Capability Map (newly available, grouped)

Verified signatures via codegraph on `/home/denkhaus/dev/gomodules/forgejo-sdk`:

| Domain                 | Key `Client` methods                                                                                                                                                                       | Option/model types                                                                        |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------- |
| **Repo labels**        | `ListRepoLabels`, `GetRepoLabel`, `CreateLabel`, `EditLabel`, `DeleteLabel`                                                                                                                | `CreateLabelOption`, `EditLabelOption`, `ListLabelsOptions`, `models.Label`               |
| **Repo CRUD**          | `SearchRepos`, `EditRepo`, `DeleteRepo`, `MirrorSync`                                                                                                                                      | `SearchRepoOptions`, `EditRepoOption`                                                     |
| **Repo topics**        | `ListRepoTopics`, `SetRepoTopics`, `AddRepoTopic`, `DeleteRepoTopic`                                                                                                                       | `ListRepoTopicsOptions`                                                                   |
| **Collaborators**      | `ListCollaborators`, `IsCollaborator`, `AddCollaborator`, `DeleteCollaborator`, `GetReviewers`                                                                                             | `ListCollaboratorsOptions`, `AddCollaboratorOption`                                       |
| **Branches**           | `RenameBranch`, `CreateBranchProtection`, `ListBranchProtections`, `EditBranchProtection`, `DeleteBranchProtection`                                                                        | `CreateBranchProtectionOption`, `EditBranchProtectionOption`                              |
| **Milestones**         | `ListRepoMilestones`, `GetMilestone`, `GetMilestoneByName`, `CreateMilestone`, `EditMilestone`, `DeleteMilestone`                                                                          | `ListMilestoneOption`, `CreateMilestoneOption`, `EditMilestoneOption`, `models.Milestone` |
| **Releases**           | `ListReleases`, `GetRelease`, `GetLatestRelease`, `CreateRelease`, `EditRelease`, `DeleteRelease`, `DeleteReleaseByTag`                                                                    | `ListReleasesOptions`, `CreateReleaseOption`, `EditReleaseOption`, `models.Release`       |
| **Release assets**     | `ListReleaseAttachments`, `GetReleaseAttachment`, `CreateReleaseAttachment`, `EditReleaseAttachment`, `DeleteReleaseAttachment`                                                            | `ListReleaseAttachmentsOptions`, `models.Attachment`                                      |
| **Issue extras**       | `CreateIssueAttachment`, `CreateIssueCommentAttachment`, issue deadline/pin/assignee/subscription/time methods                                                                             | `models.Attachment`, `CreateIssueAttachmentOption`                                        |
| **PR reviews**         | `ListPullReviews`, `GetPullReview`, `CreatePullReview`, `SubmitPullReview`, `DismissPullReview`, `UnDismissPullReview`, `DeletePullReview`, `CreateReviewRequests`, `DeleteReviewRequests` | `CreatePullReviewOptions`, `SubmitPullReviewOptions`, `PullReviewRequestOptions`          |
| **PR review comments** | `ListPullReviewComments`, `GetPullReviewComment`, `CreatePullReviewComment`, `DeletePullReviewComment`                                                                                     | `models.CreatePullReviewCommentOptions`, `models.PullReviewComment`                       |
| **Wiki**               | `ListWikiPages`, `GetWikiPage`, `CreateWikiPage`, `EditWikiPage`, `DeleteWikiPage`                                                                                                         | wiki option types                                                                         |
| **Organizations**      | `ListOrgs`, `GetOrg`, `CreateOrg`, `EditOrg`, `DeleteOrg`, `RenameOrg` (v15), org repos/teams/members                                                                                      | `CreateOrgOption`, `EditOrgOption`                                                        |
| **Org labels**         | `ListOrgLabels`, `GetOrgLabel`, `CreateOrgLabel`, `EditOrgLabel`, `DeleteOrgLabel` (v15)                                                                                                   | org label option types                                                                    |
| **Hooks**              | `ListRepoHooks`, `GetRepoHook`, `CreateRepoHook`, `EditRepoHook`, `DeleteRepoHook` (+ org/admin hooks)                                                                                     | `CreateHookOption`, `EditHookOption`                                                      |
| **Users**              | GPG keys, SSH keys, emails, `GetUserHeatmap` (v15), follow/star, avatar, app tokens                                                                                                        | user option types                                                                         |
| **Admin**              | users (create/edit/delete/rename/search/keys), orgs, repos (adopt/unadopt), quota groups/rules, cron tasks, action runners, hooks, emails                                                  | admin option types                                                                        |
| **Actions/CI**         | action runners, secrets, variables, workflows, run jobs                                                                                                                                    | action option types                                                                       |
| **Other v15**          | user/org **blocks**, **tag protections**, **git notes**, **push-mirror sync**, **sync-fork**, **activity feeds**, **avatars**, **repo flags**, activitypub, package links                  | various                                                                                   |

> Note: many SDK methods call `checkServerVersionGreaterThanOrEqual(...)` — the CLI
> wrapper should surface version-gated errors via the hint service rather than raw SDK errors.

---

## 4. Gap Analysis — PRD × SDK × CLI

| ID   | PRD Feature                                                                                 | SDK v15 method(s)                                                        | CLI service gap    | Command gap                                                     | Phase          |
| ---- | ------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ | ------------------ | --------------------------------------------------------------- | -------------- |
| P0-1 | Repository deletion                                                                         | `DeleteRepo`                                                             | wrap               | `commands/repo/delete.go`                                       | 1              |
| P0-2 | Issue deps add/remove/clear                                                                 | `Create/RemoveIssueDependency`                                           | **none (phantom)** | extend `commands/issue/deps.go`                                 | 1              |
| P0-3 | Repo label CRUD                                                                             | `Create/Edit/DeleteLabel`, `GetRepoLabel`                                | add 4 methods      | `commands/repo/labels.go`                                       | 1              |
| P1-1 | Enhanced error messages                                                                     | —                                                                        | —                  | `internal/shared/errors.go`                                     | 2              |
| P1-2 | Auth status / config                                                                        | `GetMyUserInfo`                                                          | **have**           | `commands/status.go`, `commands/config/*`                       | 2              |
| P1-3 | Repo search                                                                                 | `SearchRepos`                                                            | wrap               | `commands/repo/search.go`                                       | 2              |
| P1-4 | Branch ops                                                                                  | `RenameBranch`, branch protection                                        | wrap               | `commands/branch/{rename,protect,unprotect,merge}.go`           | 2              |
| P2-1 | Issue assignees                                                                             | `Add/RemoveAssignees`                                                    | wrap               | `commands/issue/assignees.go`                                   | 3              |
| P2-2 | Bulk operations                                                                             | compose existing                                                         | batching helper    | `commands/issue/bulk.go`, `commands/repo/bulk.go`               | 3              |
| P2-3 | Milestone mgmt                                                                              | milestone CRUD                                                           | wrap               | `commands/milestone/*`                                          | 3              |
| P2-4 | Interactive mode                                                                            | —                                                                        | —                  | `commands/interactive.go` + `--interactive`                     | 3              |
| P2-5 | Release mgmt                                                                                | release CRUD + assets                                                    | wrap               | `commands/release/*`                                            | 4              |
| P2-6 | Wiki mgmt                                                                                   | wiki CRUD                                                                | wrap               | `commands/wiki/*`                                               | 4              |
| P2-7 | Organization support                                                                        | org CRUD + repos/teams                                                   | wrap               | `commands/org/*`                                                | 4              |
| P2-8 | Collaborator mgmt                                                                           | `Add/List/DeleteCollaborator`                                            | wrap               | `commands/repo/collaborators.go`                                | 4              |
| P3-1 | Shell completion                                                                            | urfave/cli/v3 builtin                                                    | —                  | root completion cmd                                             | 2              |
| P3-2 | Examples in help                                                                            | `cli.Command.Examples`                                                   | —                  | cross-cutting                                                   | 6              |
| P3-3 | Output formatting                                                                           | —                                                                        | output svc         | `internal/output/{csv,markdown}.go`                             | 6              |
| P3-4 | Dry-run mode                                                                                | —                                                                        | service layer      | `--dry-run` flag                                                | 6 (scaffold 0) |
| P3-5 | Progress indicators                                                                         | —                                                                        | —                  | progress helper                                                 | 6              |
| —    | **Phantom exposure**                                                                        | `UpdatePullRequest`, `DeleteIssueComment`, `ListPRCommits/Files/Reviews` | **none**           | `pr update`, `issue comment delete`, `pr commits/files/reviews` | 1              |
| V15  | PR review ops                                                                               | review create/submit/dismiss/request + comments                          | wrap               | `commands/pr/review.go`                                         | 5              |
| V15  | Issue deadline/pin/attach                                                                   | deadline + pin + attachment methods                                      | wrap               | `issue deadline/pin/attach`                                     | 3/5            |
| V15  | Repo topics / org labels / hooks / avatars / activity / tag-protection / git-notes / mirror | respective methods                                                       | wrap               | `repo topics`, `org labels`, `repo hooks`, etc.                 | 4/5            |
| V15  | Admin (users/orgs/quota/cron/runners)                                                       | admin methods                                                            | wrap               | `commands/admin/*`                                              | 5              |
| V15  | Actions (runners/secrets/variables/workflows)                                               | actions methods                                                          | wrap               | `commands/actions/*`                                            | 5              |
| V15  | User (gpg/emails/heatmap/follow/block)                                                      | user methods                                                             | wrap               | `commands/user/*`, `block`                                      | 5              |

---

## 5. Phased Implementation

Each task follows the **service-interface-first** loop:
`ForgejoService method` → `forgejoImpl` (or fetcher) → `go generate ./internal/mocks/`
→ `commands/<pkg>/<name>.go` → unit test (gomock) → integration test → `just check`.

### Phase 0 — Foundations & Conventions (prerequisite)

Goal: make every later phase cheap and uniform.

- **0.1 Mock regen target.** Add `just mocks` (`go generate ./internal/mocks/`) and `just test-unit` (`go test -short ./...`). Document in `AGENTS.md`.
- **0.2 Shared flags.** Add to `internal/shared/repo.go`: `DeepFlag`, `DryRunFlag`, `ConfirmFlag`, `YesFlag`, `ProgressFlag`. Refactor inline `--deep` in `commands/issue/deps.go` to use `shared.DeepFlag`.
- **0.3 Shared errors scaffold (P1-1 foundation).** Create `internal/shared/errors.go`: `SuggestFlag(typed, defined) string` (Levenshtein), `UsageSnippet(cmd) string`, `ExitWithHint(err, cmd)`. Wire into `shared.HandleExitError`. Integrate with `internal/hint` service for categorized messages.
- **0.4 Output service extension (P3-3 foundation).** Extend `internal/output`:
  - Add `Format` values: `csv`, `markdown`, `yaml`, `minimal`; wire `MinimalIssue`/`MinimalPR`.
  - Add `PrintRepos`, `PrintBranches`, `PrintMilestones`, `PrintReleases`, `PrintLabels` (format-aware) so new commands are uniform.
  - Extend `--fields` to PRs, and apply field filtering in table/json (not only plain).
  - Add color mode `--color auto|always|never` reusing `internal/hint/tty.go` TTY detection.
  - Make `--output`/`--fields` available on **all** inspection + write commands via a shared flag set applied in each `Command()`.
- **0.5 Pagination/bulk helper.** Promote `shared.PaginateAll` usage; add `shared.BulkApply[T]` for batch operations with affected-count preview.
- **0.6 Verification.** `just check` green; `just mocks` regenerates cleanly; existing tests still pass.

### Phase 1 — Close Phantom Gaps + P0 Critical (highest ROI)

Goal: unblock core workflows; ship features whose service layer already exists.

- **1.1 P0-2 Issue deps add/remove/clear.** Extend `commands/issue/deps.go` into a subcommand group: `deps view` (current behavior), `deps add <issue> <dep>` (`--depends-on` repeated), `deps remove <issue> <dep>`, `deps clear <issue> [--all]`. Service methods **already implemented** (`Create/RemoveIssueDependency`); add a `ClearIssueDependencies` helper that lists + removes. Add cycle/validation messaging. _(Quick win — no SDK wrapping needed.)_
- **1.2 Phantom exposure — `pr update`.** New `commands/pr/update.go` (alias `edit`): `--title`, `--body`, `--state`, `--label` via `UpdatePullRequest` (`EditPullRequestOption`).
- **1.3 Phantom exposure — `issue comment delete`.** New subcommand in `commands/issue/comment.go`: `comment delete <comment-id>` via `DeleteIssueComment` (already implemented).
- **1.4 Phantom exposure — `pr commits|files|reviews`.** New `commands/pr/{commits,files,reviews}.go` thin wrappers over `ListPRCommits`/`ListPRFiles`/`ListPRReviews` with `--output`/`--fields`.
- **1.5 P0-3 Repo label CRUD.** Add service methods `CreateRepoLabel`, `UpdateRepoLabel`, `DeleteRepoLabel`, `GetRepoLabel` (wrap `CreateLabel/EditLabel/DeleteLabel/GetRepoLabel`). New `commands/repo/labels.go` subcommand group: `labels list|create|update|delete` (`--name`, `--color` hex, `--description`). Reuse `shared.ResolveLabelName` for name→ID.
- **1.6 P0-1 Repo delete.** Add `DeleteRepo` service method. New `commands/repo/delete.go`: `--force`, `--no-confirmation`, `--dry-run` (Phase 0 flag); confirmation prompt via TTY detection.
- **1.7 Tests.** Unit (gomock) for every new command + service method; integration lifecycle test that creates a repo, adds labels, adds deps, then deletes the repo (closes the PRD's "manual cleanup" pain).
- **1.8 Verification.** `just check`; integration test green against test instance.

### Phase 2 — P1 User Experience

- **2.1 P1-3 Repo search.** Wrap `SearchRepos` (`SearchRepoOptions`). New `commands/repo/search.go`: `--query`, `--topic`, `--language`, `--private`, `--owner`, `--limit`/`--page`, `--output`/`--fields`.
- **2.2 P1-4 Branch ops.** Wrap `RenameBranch`, branch-protection CRUD. New `commands/branch/rename.go`, `protect.go`, `unprotect.go`, `merge.go` (`merge` via PR auto-merge or direct merge API; `--strategy merge|rebase|squash`).
- **2.3 P1-1 Enhanced errors.** Finish `shared/errors.go`: "did you mean?" for flags (Levenshtein), missing-required-arg messages with expected shape, usage snippets. Apply at root command error handling; tests for each error scenario.
- **2.4 P1-2 Auth status / config.** New `commands/status.go` (`forgejo status`: auth state, URL, current user via `GetMyUserInfo`, token presence). New `commands/config/{show,test}.go`: `config show` (effective config + env), `config test` (connection probe via `GetMyUserInfo`). Register in `commands/root.go`.
- **2.5 P3-1 Shell completion.** Wire urfave/cli/v3 `completion` command (`bash|zsh|fish|powershell`).
- **2.6 Tests + verification.** gomock unit tests; `just check`.

### Phase 3 — P2 Workflow Enhancement

- **3.1 P2-3 Milestones.** Wrap milestone CRUD. New `commands/milestone/{list,create,view,update,delete,issues}.go`. Support `--state`, `--due-date`, name-or-id resolution (`GetMilestoneByName`). `milestone issues <m>` shows issues + open/closed progress.
- **3.2 Issue ↔ milestone.** `issue milestone set <issue> --milestone <id|name>` / `clear` via `EditIssueOption.Milestone`.
- **3.3 P2-1 Issue assignees.** Wrap `Add/RemoveAssignees`. New `commands/issue/assignees.go`: `list`, `add`, `remove`.
- **3.4 V15 issue extras.** `issue deadline set/clear` (`Create/Edit/DeleteIssueDeadline`), `issue pin/unpin`, `issue attach <file>` (`CreateIssueAttachment`), `comment attach` (`CreateIssueCommentAttachment`).
- **3.5 P2-2 Bulk operations.** New `commands/issue/bulk.go` (`close`, `label` with `--add`/`--remove`), `commands/repo/bulk.go` (`update`). Accept comma-separated lists or search queries; `--dry-run` preview with affected count; progress feedback. Use `shared.BulkApply` + `PaginateAll`.
- **3.6 P2-4 Interactive mode (MVP).** `--interactive` on `issue create` (prompt title/body/labels/milestone/assignees); optional `forgejo interactive` shell. Use `survey` or `promptui` (add dep). Graceful non-interactive fallback.
- **3.7 Tests + verification.**

### Phase 4 — P2 Extended Features

- **4.1 P2-5 Releases.** Wrap release CRUD + assets. New `commands/release/{list,create,view,update,delete}.go` + `release assets {list,upload,delete}` (`CreateReleaseAttachment`). `--tag`, `--name`, `--description`, `--draft`, `--prerelease`, `--target`.
- **4.2 P2-6 Wiki.** Wrap wiki CRUD. New `commands/wiki/{list,get,create,update,delete}.go`.
- **4.3 P2-7 Organizations.** Wrap org CRUD + `RenameOrg` (v15). New `commands/org/{list,show,repos,create,update,delete,rename}.go` (+ optional teams/members).
- **4.4 P2-8 Collaborators.** Wrap `Add/List/DeleteCollaborator`, `IsCollaborator`. New `commands/repo/collaborators.go`: `list`, `add` (`--permission`), `remove`.
- **4.5 V15 repo/org extras.** `repo topics {list,add,remove,set}`; `org labels` CRUD; `repo hooks` CRUD; `repo avatar` (get/update/delete); `repo tag-protection` CRUD; `repo notes add/list`; `repo mirror sync`; `repo sync-fork`; `activity` (repo/org/user feeds).
- **4.6 Tests + verification.**

### Phase 5 — v15 Advanced Surface (beyond PRD)

Goal: expose the new v15 capabilities the SDK now enables.

- **5.1 PR review ops.** Wrap review methods. New `commands/pr/review.go`: `list`, `create` (`--event approve|request-changes|comment`, `--body`), `submit`, `dismiss`/`undismiss`, `request`/`unrequest` reviewers. `pr review comment` (`CreatePullReviewComment`).
- **5.2 User.** New `commands/user/{info,gpg,emails,heatmap,follow,unfollow,avatar}.go` (GPG verify, heatmap, emails, follow, avatar).
- **5.3 Blocks.** `commands/block.go`: `user`, `org`, `unblock`, `list` (v15 block API).
- **5.4 Admin.** New `commands/admin/{users,orgs,quota,cron,runners,hooks,emails}.go`. Gate behind clear "admin" grouping; require admin token. Include `admin cron run`, `admin quota` groups/rules, `admin runner` register/list/delete.
- **5.5 Actions/CI.** New `commands/actions/{runners,secrets,variables,workflows,jobs}.go`. `actions secret set/get/list/delete` (repo + org + user scopes), `actions variable`, `actions runner`, `actions run list`.
- **5.6 Tests + verification.** Unit tests for each; integration where a live admin instance is available.

### Phase 6 — Polish (P3) + Test Backfill

- **6.1 P3-2 Examples in help.** Populate `cli.Command.Examples` on every command (idempotent, copy-pasteable).
- **6.2 P3-3 Output formatting.** Finish CSV/Markdown/YAML formatters; field filtering for PRs/table/json; `--color` modes; configurable default via env (`OUTPUT_FORMAT`).
- **6.3 P3-4 Dry-run.** Generalize `--dry-run` across all write operations (repo delete, bulk, label, release, branch merge, etc.) using the Phase 0 flag + service-layer preview.
- **6.4 P3-5 Progress.** Progress helper for long/bulk operations (paginated lists, bulk apply, asset uploads).
- **6.5 Test backfill.** Add tests for `commands/branch/*`, `commands/auth/*`, `commands/version.go`, and all currently-untested issue/pr/repo commands. Ensure every command has at least one gomock unit test.
- **6.6 Docs.** Update `AGENTS.md`, `README`, and the command-tree appendix in the PRD to reflect the new surface. Bump version.
- **6.7 Final verification.** `just check` + `just test-integration` green; lint clean.

---

## 6. Cross-Cutting Workstreams

### 6.1 `ForgejoService` growth strategy

One method per SDK endpoint, grouped by domain in `internal/shared/interface.go`:

- CRUD methods return `(model, error)` (drop the SDK `*Response` — matches existing convention).
- Smart/batching methods go in `internal/forgejo/fetcher.go` (e.g. `GetMilestoneProgress`).
- After each batch of additions: `go generate ./internal/mocks/` then fix mock consumers.

### 6.2 Output service unification

Every new list command calls a format-aware `Print<Type>` from `internal/output`. Field
sets live in `internal/output/fields.go` (extend `IssueFieldNames` pattern to PRs, repos,
branches, milestones, releases, labels). Default `json` for LLM use; `table`/`plain` for humans.

### 6.3 Testing strategy (from PRD + audit)

- **Unit:** table-driven, gomock `ForgejoService` + `OutputService` mocks, one `_test.go` per command.
- **Integration:** extend `tests/integration/` lifecycle to cover delete, labels, deps, milestones, releases, collaborators (with cleanup).
- **Offline:** mocks for all API responses; integration skips when `FORGEJO_URL`/`FORGEJO_TOKEN` absent.
- **Coverage gate:** add `just cover` (`go test -coverprofile`); track per-package.

### 6.4 DI & config

Register new command groups in `commands/root.go`. No new providers needed unless a new
service is introduced (e.g. an `InteractiveService` for Phase 3.6). Config additions
(e.g. default `--color`, default output) flow through `internal/config` (envconfig + YAML).

### 6.5 Version-gating & error UX

SDK methods that call `checkServerVersionGreaterThanOrEqual` will return version errors;
the CLI should map these through `internal/hint` to friendly messages ("requires Forgejo ≥ X.Y").
Surface v15-only commands with a clear note in help text.

---

## 7. Risks & Dependencies

| Risk                                             | Mitigation                                                                       |
| ------------------------------------------------ | -------------------------------------------------------------------------------- |
| SDK v15 methods require server ≥ certain version | Wrap with version checks; friendly hints; integration tests against v15.0.3      |
| Large surface area → inconsistent UX             | Phase 0 shared flags + output service enforce uniformity; code review per phase  |
| Mock drift as interface grows                    | `just mocks` target; CI runs `go generate` + git-diff check                      |
| Admin/actions commands need admin token          | Document scope; group under `admin`/`actions`; runtime permission errors → hints |
| Interactive mode adds heavy dep                  | Evaluate `survey` vs `promptui`; keep behind build/feature flag if needed        |
| Bulk ops risk destructive mistakes               | `--dry-run` default-on for `bulk`; affected-count preview; `--force` to skip     |

**Dependencies:** Phase 0 must precede all others. Phase 1 has no external blockers
(phantom methods already implemented). Phases 2–6 depend only on Phase 0 conventions.

---

## 8. Non-Goals (this plan)

- Rewriting auth/config or the DI container.
- A full TUI / persistent interactive shell (only MVP `--interactive` in Phase 3.6).
- ActivityPub / Forge outbox / package-link endpoints (niche; defer).
- Dropping the JSON-default, token-efficient output contract.
- Replacing urfave/cli/v3.

---

## 9. Suggested Sequencing (quick wins first)

1. **Phase 0** (foundations) — enables everything.
2. **Phase 1** (phantoms + P0) — highest ROI, several features nearly free.
3. **Phase 2** (P1 UX) — high visibility.
4. **Phase 3** (P2 workflow) — milestones, assignees, bulk.
5. **Phase 4** (P2 extended) — releases, wiki, org, collaborators.
6. **Phase 5** (v15 advanced) — reviews, admin, actions, user.
7. **Phase 6** (polish + test backfill) — ship quality.

Each phase is independently shippable. Phases 1–2 alone close every P0/P1 gap and
expose all phantom methods — a meaningful release on their own.

---

## Appendix A — New Command Tree (planned, post-plan)

```
forgejo
├── login, logout, status, version
├── config {show, test}
├── completion {bash,zsh,fish,powershell}
├── issue
│   ├── list, view, create (--interactive), update, close, reopen
│   ├── comment {add, delete}
│   ├── label, deps {view, add, remove, clear}
│   ├── ready, assignees {list, add, remove}
│   ├── milestone {set, clear}, deadline {set, clear}
│   ├── pin, unpin, attach
│   └── bulk {close, label}
├── pr
│   ├── list, view, create, update, merge, close, comment, label
│   ├── commits, files
│   ├── review {list, create, submit, dismiss, request, comment}
│   └── milestones
├── repo
│   ├── list, search, view, create, delete
│   ├── labels {list, create, update, delete}
│   ├── collaborators {list, add, remove}
│   ├── topics {list, add, remove, set}
│   ├── hooks {list, create, update, delete}
│   ├── tag-protection {list, create, delete}
│   ├── notes {add, list}, avatar, mirror sync, sync-fork
│   └── bulk {update}
├── branch
│   ├── list, create, delete, rename
│   ├── protect, unprotect, merge
├── milestone {list, create, view, update, delete, issues}
├── release {list, create, view, update, delete} + assets {list, upload, delete}
├── wiki {list, get, create, update, delete}
├── org {list, show, repos, create, update, delete, rename, labels}
├── user {info, gpg, emails, heatmap, follow, unfollow, avatar}
├── block {user, org, unblock, list}
├── admin {users, orgs, quota, cron, runners, hooks, emails}
├── actions {runners, secrets, variables, workflows, jobs}
└── activity {repo, org, user}
```

## Appendix B — Feature → SDK method quick index

(See §3 Capability Map and §4 Gap Analysis for full signatures.)
