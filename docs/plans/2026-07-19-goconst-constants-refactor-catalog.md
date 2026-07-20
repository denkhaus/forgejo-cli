# goconst constants refactor — site catalog

**Companion to** `docs/plans/2026-07-19-goconst-constants-refactor-plan.md`.

Generated from `golangci-lint run --max-issues-per-linter 0 --max-same-issues 0`. Every site is a **goconst-reported location** (`path:line`) — the authoritative, noise-free set of what to fix. `occ` is goconst's total-occurrence count for that string; a string may be reported at fewer sites than its occurrence count, so when extracting also grep the same file for any remaining literal of the same value.

> **Proposed assignments** — constant names are a heuristic CamelCase slug; refine per package. `Field*` = lowercase JSON/API field key; `Header*` = capitalized display header; `Args*` = CLI ArgsUsage placeholder; `test*` = unexported test-fixture constant. No struct-tag noise (goconst does not flag struct tags).

## Summary
- unique flagged strings: **166**
- goconst-reported sites: **442**
- scope: prod 30 / test 103 / mixed 33
- by section: A=9 (ArgsUsage), B=24 (output field keys/headers), C=4 (cross-package idents), D=26 (per-package), E=103 (test fixtures)

## A. ArgsUsage placeholders → `commands/<group>/args.go`

| const | value | occ | scope | pkgs | reported sites (file:line) |
|---|---|---|---|---|---|
| `ArgsIssueNumber` | `<issue-number>` | 14 | prod | commands/issue | commands/issue/assignees.go:20 commands/issue/close.go:19 commands/issue/comment.go:32 commands/issue/deadline.go:30 commands/issue/deps.go:34 commands/issue/milestone.go:31 commands/issue/pin.go:29 commands/issue/reopen.go:19 commands/issue/update.go:19 commands/issue/view.go:18 |
| `ArgsOrg` | `<org>` | 11 | prod | commands/org | commands/org/actions.go:51 commands/org/actions_runners.go:31 commands/org/members.go:19 commands/org/org.go:40 commands/org/repos.go:19 commands/org/teams.go:32 |
| `ArgsPrNumber` | `<pr-number>` | 11 | prod | commands/pr | commands/pr/close.go:19 commands/pr/comment.go:18 commands/pr/inspect.go:38 commands/pr/merge.go:21 commands/pr/review.go:35 commands/pr/update.go:19 commands/pr/view.go:18 |
| `ArgsName` | `<name>` | 5 | prod | commands/user | commands/user/actions.go:89 |
| `ArgsOrgName` | `<org> <name>` | 5 | prod | commands/org | commands/org/actions.go:83 |
| `ArgsBranchName` | `<branch-name>` | 4 | prod | commands/branch | commands/branch/create.go:18 commands/branch/delete.go:19 commands/branch/protect.go:18 commands/branch/unprotect.go:18 |
| `ArgsMilestoneIdOrName` | `<milestone-id-or-name>` | 4 | prod | commands/milestone | commands/milestone/delete.go:19 commands/milestone/issues.go:22 commands/milestone/update.go:20 commands/milestone/view.go:18 |
| `ArgsPageName` | `<page-name>` | 3 | prod | commands/wiki | commands/wiki/update.go:20 commands/wiki/wiki.go:34 |
| `ArgsUsername` | `<username>` | 3 | prod | commands/user | commands/user/user.go:34 |

## B. Output field keys / headers → `internal/output/fields.go`

| const | value | occ | scope | pkgs | reported sites (file:line) |
|---|---|---|---|---|---|
| `FieldNum` | `num` | 38 | mixed | commands/issue,internal/output | commands/issue/close.go:72 commands/issue/deps.go:233 commands/issue/reopen.go:72 commands/issue/update.go:78 internal/output/action_runs_test.go:172 internal/output/fields.go:13 internal/output/fields_test.go:22 internal/output/formats_test.go:82 internal/output/minimal.go:12 internal/output/render_test.go:185 |
| `FieldTitle` | `title` | 31 | mixed | commands/issue,commands/pr,commands/release,internal/output | commands/issue/close.go:73 commands/issue/create.go:24 commands/issue/deps.go:265 commands/issue/reopen.go:73 commands/issue/update.go:23 commands/pr/close.go:73 commands/pr/create.go:23 commands/pr/update.go:23 commands/release/create.go:21 commands/release/helpers_test.go:52 commands/release/update.go:24 internal/output/minimal.go:13 |
| `FieldState` | `state` | 18 | mixed | commands/issue,commands/milestone,commands/pr,internal/output | commands/issue/close.go:74 commands/issue/deps.go:264 commands/issue/list.go:30 commands/issue/reopen.go:74 commands/issue/update.go:80 commands/milestone/create.go:23 commands/milestone/issues.go:29 commands/milestone/issues_test.go:26 commands/milestone/list.go:27 commands/milestone/update.go:25 commands/pr/close.go:74 commands/pr/list.go:30 commands/pr/update.go:31 internal/output/fields_test.go:31 internal/output/minimal.go:14 internal/output/service.go:200 internal/output/service_test.go:155 |
| `FieldLabels` | `labels` | 14 | mixed | internal/output | internal/output/action_runners_test.go:265 internal/output/minimal.go:15 internal/output/service.go:206 internal/output/service_test.go:150 |
| `FieldName` | `name` | 12 | prod | commands/repo,internal/output | commands/repo/create.go:20 commands/repo/labels.go:49 internal/output/action_runners.go:72 |
| `FieldSuccess` | `success` | 12 | mixed | commands/issue,commands/pr,internal/output | commands/issue/label.go:119 commands/pr/close.go:70 commands/pr/label.go:119 internal/output/service_test.go:117 |
| `HeaderState` | `State` | 5 | prod | internal/output | internal/output/fields.go:15 |
| `FieldMergeable` | `mergeable` | 5 | mixed | internal/output | internal/output/fields.go:26 internal/output/fields_test.go:111 internal/output/minimal.go:25 internal/output/service.go:398 |
| `FieldStatus` | `status` | 5 | mixed | commands/issue,internal/output | commands/issue/close.go:70 commands/issue/deps.go:150 commands/issue/reopen.go:70 commands/issue/update.go:76 internal/output/action_runners.go:74 internal/output/action_runners_test.go:253 internal/output/action_runs.go:82 internal/output/service.go:267 |
| `HeaderTitle` | `Title` | 4 | mixed | internal/output | internal/output/fields.go:14 internal/output/formats_test.go:152 |
| `FieldAuthor` | `author` | 4 | mixed | internal/output | internal/output/fields.go:16 internal/output/fields_test.go:42 internal/output/print_types.go:112 internal/output/service.go:202 |
| `FieldCanMerge` | `can_merge` | 4 | mixed | internal/output | internal/output/print_types.go:13 internal/output/print_types_test.go:370 |
| `FieldClosedIssues` | `closed_issues` | 4 | mixed | internal/output | internal/output/print_types.go:14 internal/output/print_types_test.go:402 |
| `FieldColor` | `color` | 4 | mixed | internal/output | internal/output/print_types.go:16 internal/output/print_types_test.go:466 |
| `FieldDraft` | `draft` | 4 | mixed | commands/release,internal/output | commands/release/create.go:24 commands/release/update.go:27 internal/output/print_types.go:15 internal/output/print_types_test.go:434 |
| `FieldFullName` | `full_name` | 4 | prod | internal/output | internal/output/print_types.go:12 |
| `HeaderLabels` | `Labels` | 3 | prod | internal/output | internal/output/action_runners.go:128 internal/output/fields.go:17 |
| `FieldAssignee` | `assignee` | 3 | mixed | commands/issue,internal/output | commands/issue/assignees.go:18 commands/issue/create.go:36 commands/issue/update.go:31 internal/output/fields.go:27 internal/output/fields_test.go:130 internal/output/service.go:400 |
| `FieldAuto` | `auto` | 3 | prod | internal/output | internal/output/service.go:123 |
| `FieldBody` | `body` | 3 | mixed | commands/issue,commands/pr,commands/release,internal/output | commands/issue/comment.go:36 commands/issue/create.go:28 commands/issue/update.go:27 commands/pr/comment.go:22 commands/pr/create.go:28 commands/pr/review.go:49 commands/pr/update.go:27 commands/release/create.go:22 commands/release/update.go:25 commands/release/view_test.go:27 internal/output/fields.go:18 |
| `FieldDescription` | `description` | 3 | prod | commands/repo | commands/repo/create.go:25 commands/repo/labels.go:51 |
| `FieldPrerelease` | `prerelease` | 3 | prod | commands/release | commands/release/create.go:25 commands/release/update.go:28 |
| `FieldTarget` | `target` | 3 | prod | commands/release | commands/release/create.go:23 commands/release/update.go:26 |
| `FieldVersion` | `version` | 3 | mixed | internal/output | internal/output/action_runners.go:80 internal/output/action_runners_test.go:277 |

## C. Cross-package identifiers → `internal/constants/`

| const | value | occ | scope | pkgs | reported sites (file:line) |
|---|---|---|---|---|---|
| `Open` | `open` | 14 | mixed | commands/issue,commands/pr,internal/output,internal/shared | commands/issue/list.go:32 commands/issue/reopen.go:17 commands/issue/update_test.go:40 commands/pr/list.go:32 commands/pr/update_test.go:111 internal/output/fields_test.go:12 internal/output/print_types_test.go:148 internal/shared/errors_test.go:91 |
| `List` | `list` | 5 | mixed | commands/org,commands/repo,internal/shared | commands/org/actions_runners.go:28 commands/org/list.go:16 commands/org/teams.go:29 commands/org/teams_test.go:21 commands/repo/collaborators.go:30 commands/repo/labels.go:30 commands/repo/list.go:19 commands/repo/topics.go:31 internal/shared/errors_test.go:39 internal/shared/parse.go:95 internal/shared/parse_test.go:127 |
| `Comment` | `comment` | 3 | mixed | commands/issue,commands/pr,internal/shared | commands/issue/close.go:23 commands/issue/comment.go:18 commands/issue/reopen.go:23 commands/pr/close.go:23 commands/pr/comment.go:16 commands/pr/merge.go:41 commands/pr/review.go:48 commands/pr/review_test.go:33 internal/shared/parse_test.go:117 |
| `Main` | `main` | 3 | mixed | commands/pr,internal/output,internal/shared | commands/pr/create.go:39 commands/pr/view_test.go:25 internal/output/print_types_test.go:48 internal/shared/action_runs_test.go:18 internal/shared/listitems_test.go:22 |

## D. Per-package constants

| const | value | occ | scope | pkgs | reported sites (file:line) |
|---|---|---|---|---|---|
| `Set` | `set` | 6 | prod | commands/issue | commands/issue/assignees.go:23 commands/issue/deadline.go:28 commands/issue/label.go:34 commands/issue/milestone.go:29 commands/issue/pin.go:27 |
| `Resource` | `resource` | 5 | mixed | internal/shared | internal/shared/parse.go:96 internal/shared/parse_test.go:128 |
| `Action` | `action` | 4 | prod | commands/issue | commands/issue/bulk.go:153 commands/issue/close.go:71 commands/issue/reopen.go:71 commands/issue/update.go:77 |
| `Approve` | `approve` | 4 | mixed | commands/pr | commands/pr/review.go:248 commands/pr/review_test.go:27 |
| `Clear` | `clear` | 4 | prod | commands/issue | commands/issue/deadline.go:41 commands/issue/deps.go:81 commands/issue/milestone.go:42 commands/issue/pin.go:37 |
| `DependsOn` | `depends-on` | 4 | mixed | commands/issue | commands/issue/deps.go:52 commands/issue/deps_test.go:38 |
| `Issue` | `issue` | 4 | mixed | commands/issue | commands/issue/deps.go:148 commands/issue/deps_test.go:47 commands/issue/issue.go:11 |
| `IssueCreate` | `issue create` | 4 | mixed | internal/hint | internal/hint/service.go:117 internal/hint/service_test.go:255 |
| `Label` | `label` | 4 | prod | commands/issue | commands/issue/bulk.go:43 commands/issue/create.go:32 commands/issue/label.go:19 commands/issue/list.go:45 |
| `Repo` | `repo` | 4 | mixed | internal/shared | internal/shared/errors_test.go:40 internal/shared/repo.go:24 internal/shared/repo_test.go:22 |
| `Topics` | `topics` | 4 | prod | commands/repo | commands/repo/topics.go:17 |
| `NewTitle` | `New title` | 3 | mixed | commands/pr | commands/pr/update.go:24 commands/pr/update_test.go:63 |
| `Add` | `add` | 3 | prod | commands/issue,commands/repo | commands/issue/assignees.go:24 commands/issue/bulk.go:49 commands/issue/comment.go:30 commands/issue/deps.go:46 commands/issue/label.go:26 commands/repo/collaborators.go:43 commands/repo/notes.go:27 commands/repo/topics.go:44 |
| `Bulk` | `bulk` | 3 | mixed | commands/issue | commands/issue/bulk.go:19 commands/issue/bulk_test.go:25 |
| `Close` | `close` | 3 | mixed | internal/shared | internal/shared/parse.go:93 internal/shared/parse_test.go:112 |
| `Delete` | `delete` | 3 | prod | commands/repo | commands/repo/delete.go:20 commands/repo/labels.go:75 |
| `Deps` | `deps` | 3 | prod | commands/issue | commands/issue/deps.go:17 |
| `Limit` | `limit` | 3 | mixed | commands/pr | commands/pr/inspect.go:21 commands/pr/list.go:35 commands/pr/update_test.go:39 |
| `Members` | `members` | 3 | prod | commands/org | commands/org/members.go:16 commands/org/teams.go:39 |
| `Message` | `message` | 3 | prod | commands/issue | commands/issue/close.go:75 commands/issue/reopen.go:75 commands/issue/update.go:81 |
| `Org` | `org` | 3 | prod | commands/block | commands/block/block.go:40 |
| `Page` | `page` | 3 | mixed | commands/pr | commands/pr/inspect.go:26 commands/pr/list.go:40 commands/pr/update_test.go:38 |
| `Remove` | `remove` | 3 | prod | commands/issue,commands/pr | commands/issue/assignees.go:25 commands/issue/bulk.go:50 commands/issue/deps.go:63 commands/issue/label.go:30 commands/pr/label.go:30 commands/pr/review.go:63 |
| `RequestChanges` | `request-changes` | 3 | mixed | commands/pr | commands/pr/review.go:250 commands/pr/review_test.go:30 |
| `Tag` | `tag` | 3 | prod | commands/release | commands/release/create.go:20 commands/release/update.go:23 |
| `Text` | `text` | 3 | mixed | internal/config | internal/config/service.go:110 internal/config/service_test.go:42 |

## E. Test-fixture data → test-local constants (unexported)

| const | value | occ | scope | pkgs | reported sites (file:line) |
|---|---|---|---|---|---|
| `testAlice` | `alice` | 19 | test | commands/issue | commands/issue/assignees_test.go:44 commands/issue/list_test.go:176 commands/issue/update_test.go:66 |
| `testActive` | `active` | 14 | test | internal/output | internal/output/action_runners_test.go:24 |
| `testBob` | `bob` | 13 | test | commands/issue | commands/issue/list_test.go:173 commands/issue/update_test.go:81 |
| `testEmptyList` | `empty list` | 12 | test | internal/output | internal/output/action_runners_test.go:30 internal/output/action_runs_test.go:30 internal/output/print_types_test.go:29 |
| `testBug` | `Bug` | 10 | test | internal/output | internal/output/formats_test.go:30 internal/output/render_test.go:23 |
| `testClosed` | `closed` | 8 | test | internal/output,internal/shared | internal/output/fields_test.go:80 internal/output/print_types_test.go:149 internal/shared/errors_test.go:92 internal/shared/listitems_test.go:128 |
| `testV10` | `v1.0` | 8 | test | commands/issue,commands/milestone | commands/issue/milestone_test.go:38 commands/milestone/create_test.go:33 commands/milestone/helpers_test.go:99 commands/milestone/issues_test.go:42 |
| `testCiYml` | `ci.yml` | 7 | test | internal/output | internal/output/action_runs_test.go:24 |
| `testLinux` | `linux` | 7 | test | commands/org,commands/user | commands/org/actions_test.go:273 commands/user/actions_test.go:437 |
| `testMyVar` | `my-var` | 7 | test | commands/user | commands/user/actions_test.go:223 |
| `testTrue` | `true` | 7 | test | internal/output | internal/output/print_types_test.go:334 |
| `testFeature` | `Feature` | 6 | test | internal/output | internal/output/formats_test.go:141 internal/output/render_test.go:24 |
| `testName` | `Name` | 6 | test | internal/output | internal/output/formats_test.go:138 internal/output/render_test.go:342 |
| `testBug` | `bug` | 6 | test | commands/issue,commands/pr,commands/repo,internal/forgejo,internal/output,internal/shared | commands/issue/bulk_test.go:69 commands/issue/create_test.go:28 commands/issue/label_test.go:71 commands/issue/list_test.go:28 commands/issue/view_test.go:143 commands/pr/create_test.go:28 commands/pr/label_test.go:71 commands/pr/list_test.go:21 commands/repo/labels_test.go:49 internal/forgejo/service_test.go:191 internal/output/fields_test.go:79 internal/output/minimal_test.go:138 internal/output/render_test.go:57 internal/output/service_test.go:172 internal/shared/bulk_test.go:143 internal/shared/label_test.go:18 internal/shared/listitems_test.go:192 internal/shared/utils_test.go:12 |
| `testCharlie` | `charlie` | 6 | test | commands/issue | commands/issue/assignees_test.go:55 commands/issue/list_test.go:185 |
| `testCleanup` | `cleanup` | 6 | test | commands/admin | commands/admin/admin_test.go:38 |
| `testHttpsForgejoExampleCom` | `https://forgejo.example.com` | 6 | test | internal/config | internal/config/service_test.go:37 |
| `testPush` | `push` | 6 | test | commands/actions,internal/output | commands/actions/runs_test.go:21 internal/output/action_runs_test.go:146 |
| `testReadyToReview` | `ready-to-review` | 6 | test | commands/pr | commands/pr/list_test.go:24 |
| `testTestToken` | `test-token` | 6 | test | internal/config | internal/config/service_test.go:38 |
| `testBugReport` | `Bug report` | 5 | test | internal/output | internal/output/minimal_test.go:26 |
| `testNewIssue` | `New Issue` | 5 | test | internal/forgejo | internal/forgejo/service_test.go:91 |
| `testNewPr` | `New PR` | 5 | test | internal/forgejo | internal/forgejo/service_test.go:351 |
| `testPageWithSpecialChars123` | `Page-With-Special_Chars.123` | 5 | test | commands/wiki | commands/wiki/create_test.go:54 commands/wiki/wiki_test.go:54 |
| `testPagename` | `PageName` | 5 | test | commands/wiki | commands/wiki/wiki_test.go:38 |
| `testAbc123` | `abc123` | 5 | test | internal/output | internal/output/action_runs_test.go:79 internal/output/print_types_test.go:110 |
| `testAmd64` | `amd64` | 5 | test | internal/output | internal/output/action_runners_test.go:77 |
| `testApproved` | `approved` | 5 | test | commands/pr | commands/pr/inspect_test.go:193 commands/pr/review_test.go:28 commands/pr/view_test.go:141 |
| `testEmptyRows` | `empty rows` | 5 | test | internal/output | internal/output/formats_test.go:162 internal/output/render_test.go:43 |
| `testFalse` | `false` | 5 | test | internal/output | internal/output/print_types_test.go:333 |
| `testFeatureBranch` | `feature-branch` | 5 | test | commands/pr,internal/forgejo | commands/pr/merge_test.go:291 commands/pr/view_test.go:24 internal/forgejo/service_test.go:506 |
| `testMerge` | `merge` | 5 | test | internal/shared | internal/shared/errors_test.go:135 internal/shared/parse_test.go:122 |
| `testNewRepo` | `new-repo` | 5 | test | internal/forgejo | internal/forgejo/service_test.go:444 |
| `testOwnerRepo1` | `owner/repo1` | 5 | test | internal/output | internal/output/print_types_test.go:23 |
| `testPullRequest` | `pull_request` | 5 | test | commands/actions | commands/actions/runs_test.go:27 |
| `testReturnsErrorOnServiceFailure` | `returns error on service failure` | 5 | test | commands/actions,commands/admin,commands/block,commands/user,commands/wiki | commands/actions/actions_test.go:43 commands/actions/runners_test.go:34 commands/actions/runs_test.go:128 commands/admin/admin_test.go:43 commands/block/block_test.go:45 commands/user/actions_test.go:27 commands/user/user_test.go:45 commands/wiki/create_test.go:33 commands/wiki/list_test.go:31 commands/wiki/update_test.go:33 commands/wiki/wiki_test.go:45 |
| `testTest` | `test` | 5 | test | internal/hint | internal/hint/service_test.go:186 |
| `testUpdateIssueError` | `update issue error` | 5 | test | commands/issue | commands/issue/assignees_test.go:168 commands/issue/close_test.go:84 commands/issue/deadline_test.go:72 commands/issue/milestone_test.go:80 commands/issue/reopen_test.go:84 |
| `testV100` | `v1.0.0` | 5 | test | commands/release | commands/release/create_test.go:35 commands/release/edge_cases_test.go:252 commands/release/error_paths_test.go:96 |
| `testV23000` | `v2.300.0` | 5 | test | internal/output | internal/output/action_runners_test.go:78 |
| `testX64` | `x64` | 5 | test | commands/user | commands/user/actions_test.go:443 |
| `testFf0000` | `#ff0000` | 4 | test | internal/output | internal/output/print_types_test.go:271 |
| `test1m30s` | `1m30s` | 4 | test | internal/output | internal/output/action_runs_test.go:81 |
| `testFeatureRequest` | `Feature request` | 4 | test | internal/output | internal/output/minimal_test.go:42 |
| `testNewBody` | `New body` | 4 | test | commands/issue | commands/issue/update_test.go:50 |
| `testTest` | `Test` | 4 | test | commands/issue,internal/output | commands/issue/assignees_test.go:43 commands/issue/deadline_test.go:36 commands/issue/milestone_test.go:37 commands/issue/update_test.go:55 internal/output/action_runs_test.go:25 |
| `testTestBody` | `Test body` | 4 | test | commands/issue | commands/issue/view_test.go:50 |
| `testVersion10` | `Version 1.0` | 4 | test | internal/output | internal/output/print_types_test.go:208 |
| `testDevelop` | `develop` | 4 | test | internal/output | internal/output/print_types_test.go:89 |
| `testFeature` | `feature` | 4 | test | commands/issue,internal/forgejo,internal/output | commands/issue/list_test.go:25 internal/forgejo/service_test.go:192 internal/output/render_test.go:58 |
| `testIdle` | `idle` | 4 | test | internal/output | internal/output/action_runners_test.go:108 |
| `testInvalidRepositoryFormat` | `invalid repository format` | 4 | test | internal/shared | internal/shared/repo_test.go:52 |
| `testMerged` | `merged` | 4 | test | commands/pr | commands/pr/list_test.go:33 |
| `testMySecret` | `my-secret` | 4 | test | commands/user | commands/user/actions_test.go:71 |
| `testOffline` | `offline` | 4 | test | internal/output | internal/output/action_runners_test.go:25 |
| `testOwner` | `owner` | 4 | test | internal/shared | internal/shared/listitems_test.go:24 internal/shared/repo_test.go:21 |
| `testOwnerRepo2` | `owner/repo2` | 4 | test | internal/output | internal/output/print_types_test.go:24 |
| `testPrCreate` | `pr create` | 4 | test | internal/hint | internal/hint/service_test.go:260 |
| `testPriority` | `priority` | 4 | test | commands/issue | commands/issue/list_test.go:48 commands/issue/view_test.go:144 |
| `testReadyToMerge` | `ready-to-merge` | 4 | test | commands/issue,commands/pr,internal/shared | commands/issue/label_test.go:73 commands/pr/label_test.go:73 internal/shared/label_test.go:20 |
| `testTestorg` | `testorg` | 4 | test | commands/block | commands/block/block_test.go:90 |
| `testTestuser` | `testuser` | 4 | test | commands/block,commands/issue,commands/user,internal/forgejo,internal/output | commands/block/block_test.go:38 commands/issue/comment_test.go:37 commands/issue/view_test.go:51 commands/user/user_test.go:38 internal/forgejo/service_test.go:543 internal/output/action_runs_test.go:80 |
| `testUser1` | `user1` | 4 | test | commands/pr,internal/output | commands/pr/review_test.go:168 internal/output/action_runs_test.go:247 |
| `testV200` | `v2.0.0` | 4 | test | internal/output | internal/output/action_runners_test.go:251 |
| `test00ff00` | `#00ff00` | 3 | test | internal/output | internal/output/print_types_test.go:272 |
| `testCiPipeline` | `CI Pipeline` | 3 | test | internal/output | internal/output/action_runs_test.go:75 |
| `testClosingThis` | `Closing this` | 3 | test | commands/pr | commands/pr/close_test.go:51 |
| `testFixBug` | `Fix bug` | 3 | test | commands/pr | commands/pr/close_test.go:45 |
| `testLooksGoodToMe` | `Looks good to me` | 3 | test | commands/pr | commands/pr/comment_test.go:39 |
| `testNewSecret` | `NEW_SECRET` | 3 | test | internal/forgejo | internal/forgejo/service_test.go:2346 |
| `testNewComment` | `New Comment` | 3 | test | internal/forgejo | internal/forgejo/service_test.go:153 |
| `testNewTitle` | `New Title` | 3 | test | commands/issue,commands/milestone | commands/issue/update_test.go:34 commands/milestone/update_delete_test.go:55 |
| `testNewpage` | `NewPage` | 3 | test | commands/wiki | commands/wiki/create_test.go:24 |
| `testProductionRunner` | `Production runner` | 3 | test | internal/output | internal/output/action_runners_test.go:79 |
| `testTestIssue` | `Test Issue` | 3 | test | commands/issue,internal/forgejo | commands/issue/close_test.go:40 commands/issue/reopen_test.go:40 commands/issue/view_test.go:48 internal/forgejo/service_test.go:75 |
| `testTestPr` | `Test PR` | 3 | test | internal/forgejo | internal/forgejo/service_test.go:335 |
| `testUpdatedIssue` | `Updated Issue` | 3 | test | internal/forgejo | internal/forgejo/service_test.go:109 |
| `testUpdatedPr` | `Updated PR` | 3 | test | internal/forgejo | internal/forgejo/service_test.go:369 |
| `testUpdatedtitle` | `UpdatedTitle` | 3 | test | commands/wiki | commands/wiki/update_test.go:24 |
| `testVersion20` | `Version 2.0` | 3 | test | internal/output | internal/output/print_types_test.go:209 |
| `testAbc123Def` | `abc-123-def` | 3 | test | internal/output | internal/output/action_runners_test.go:80 |
| `testBasic` | `basic` | 3 | test | internal/output | internal/output/action_runners_test.go:107 |
| `testDeleteBranchFailsButMergeSucceedsWithWarning` | `delete branch fails but merge succeeds with warning` | 3 | test | commands/pr | commands/pr/merge_test.go:243 |
| `testDonTHaveWriteAccess` | `don't have write access` | 3 | test | internal/hint | internal/hint/service_test.go:395 |
| `testEnhancement` | `enhancement` | 3 | test | commands/issue,commands/pr,internal/output,internal/shared | commands/issue/label_test.go:72 commands/pr/label_test.go:72 internal/output/minimal_test.go:45 internal/output/render_test.go:87 internal/shared/label_test.go:19 internal/shared/listitems_test.go:226 |
| `testFullRunView` | `full run view` | 3 | test | internal/output | internal/output/action_runs_test.go:72 |
| `testFullRunnerView` | `full runner view` | 3 | test | internal/output | internal/output/action_runners_test.go:72 |
| `testHttpsGitExampleCom` | `https://git.example.com` | 3 | test | internal/config | internal/config/file_test.go:22 |
| `testMinimalRunView` | `minimal run view` | 3 | test | internal/output | internal/output/action_runs_test.go:90 |
| `testMinimalRunner` | `minimal runner` | 3 | test | internal/output | internal/output/action_runners_test.go:104 |
| `testPending` | `pending` | 3 | test | commands/pr | commands/pr/inspect_test.go:194 commands/pr/view_test.go:37 |
| `testProd` | `prod` | 3 | test | internal/output | internal/output/action_runners_test.go:248 internal/output/action_runs_test.go:181 |
| `testProdRunner` | `prod-runner` | 3 | test | internal/output | internal/output/action_runners_test.go:75 |
| `testRequestChanges` | `request_changes` | 3 | test | commands/pr | commands/pr/review_test.go:31 |
| `testSecretvalue` | `secretvalue` | 3 | test | internal/forgejo | internal/forgejo/service_test.go:2347 |
| `testSimpleTable` | `simple table` | 3 | test | internal/output | internal/output/formats_test.go:137 internal/output/render_test.go:341 |
| `testTestRepo` | `test-repo` | 3 | test | internal/forgejo | internal/forgejo/service_test.go:409 |
| `testUnknown` | `unknown` | 3 | test | internal/hint | internal/hint/service_test.go:285 |
| `testUnsupportedProtocolScheme` | `unsupported protocol scheme` | 3 | test | internal/auth | internal/auth/service_extra_test.go:36 |
| `testV20` | `v2.0` | 3 | test | internal/forgejo,internal/output,internal/shared | internal/forgejo/service_test.go:1588 internal/output/action_runners_test.go:324 internal/shared/listitems_test.go:127 |
| `testView` | `view` | 3 | test | internal/shared | internal/shared/parse_test.go:107 |
| `testWindows` | `windows` | 3 | test | internal/output | internal/output/action_runners_test.go:262 |
| `testWontfix` | `wontfix` | 3 | test | commands/issue,commands/pr | commands/issue/label_test.go:376 commands/pr/label_test.go:349 |

## F. Per-file checklist (every reported site, with proposed const)

**commands/actions/actions_test.go** (1)
- L43: `returns error on service failure` → test-local const (`testReturnsErrorOnServiceFailure`)

**commands/actions/runners_test.go** (1)
- L34: `returns error on service failure` → test-local const (`testReturnsErrorOnServiceFailure`)

**commands/actions/runs_test.go** (3)
- L21: `push` → test-local const (`testPush`)
- L27: `pull_request` → test-local const (`testPullRequest`)
- L128: `returns error on service failure` → test-local const (`testReturnsErrorOnServiceFailure`)

**commands/admin/admin_test.go** (2)
- L38: `cleanup` → test-local const (`testCleanup`)
- L43: `returns error on service failure` → test-local const (`testReturnsErrorOnServiceFailure`)

**commands/block/block.go** (1)
- L40: `org` → extract const (`Org`)

**commands/block/block_test.go** (3)
- L38: `testuser` → test-local const (`testTestuser`)
- L45: `returns error on service failure` → test-local const (`testReturnsErrorOnServiceFailure`)
- L90: `testorg` → test-local const (`testTestorg`)

**commands/branch/create.go** (1)
- L18: `<branch-name>` → extract const (`ArgsBranchName`)

**commands/branch/delete.go** (1)
- L19: `<branch-name>` → extract const (`ArgsBranchName`)

**commands/branch/protect.go** (1)
- L18: `<branch-name>` → extract const (`ArgsBranchName`)

**commands/branch/unprotect.go** (1)
- L18: `<branch-name>` → extract const (`ArgsBranchName`)

**commands/issue/assignees.go** (5)
- L18: `assignee` → extract const (import where used) (`FieldAssignee`)
- L20: `<issue-number>` → extract const (`ArgsIssueNumber`)
- L23: `set` → extract const (`Set`)
- L24: `add` → extract const (`Add`)
- L25: `remove` → extract const (`Remove`)

**commands/issue/assignees_test.go** (4)
- L43: `Test` → test-local const (`testTest`)
- L44: `alice` → test-local const (`testAlice`)
- L55: `charlie` → test-local const (`testCharlie`)
- L168: `update issue error` → test-local const (`testUpdateIssueError`)

**commands/issue/bulk.go** (5)
- L19: `bulk` → extract const (`Bulk`)
- L43: `label` → extract const (`Label`)
- L49: `add` → extract const (`Add`)
- L50: `remove` → extract const (`Remove`)
- L153: `action` → extract const (`Action`)

**commands/issue/bulk_test.go** (2)
- L25: `bulk` → extract const (`Bulk`)
- L69: `bug` → test-local const (`testBug`)

**commands/issue/close.go** (8)
- L19: `<issue-number>` → extract const (`ArgsIssueNumber`)
- L23: `comment` → extract const (`Comment`)
- L70: `status` → extract const (import where used) (`FieldStatus`)
- L71: `action` → extract const (`Action`)
- L72: `num` → extract const (import where used) (`FieldNum`)
- L73: `title` → extract const (import where used) (`FieldTitle`)
- L74: `state` → extract const (import where used) (`FieldState`)
- L75: `message` → extract const (`Message`)

**commands/issue/close_test.go** (2)
- L40: `Test Issue` → test-local const (`testTestIssue`)
- L84: `update issue error` → test-local const (`testUpdateIssueError`)

**commands/issue/comment.go** (4)
- L18: `comment` → extract const (`Comment`)
- L30: `add` → extract const (`Add`)
- L32: `<issue-number>` → extract const (`ArgsIssueNumber`)
- L36: `body` → extract const (import where used) (`FieldBody`)

**commands/issue/comment_test.go** (1)
- L37: `testuser` → test-local const (`testTestuser`)

**commands/issue/create.go** (4)
- L24: `title` → extract const (import where used) (`FieldTitle`)
- L28: `body` → extract const (import where used) (`FieldBody`)
- L32: `label` → extract const (`Label`)
- L36: `assignee` → extract const (import where used) (`FieldAssignee`)

**commands/issue/create_test.go** (1)
- L28: `bug` → test-local const (`testBug`)

**commands/issue/deadline.go** (3)
- L28: `set` → extract const (`Set`)
- L30: `<issue-number>` → extract const (`ArgsIssueNumber`)
- L41: `clear` → extract const (`Clear`)

**commands/issue/deadline_test.go** (2)
- L36: `Test` → test-local const (`testTest`)
- L72: `update issue error` → test-local const (`testUpdateIssueError`)

**commands/issue/deps.go** (11)
- L17: `deps` → extract const (`Deps`)
- L34: `<issue-number>` → extract const (`ArgsIssueNumber`)
- L46: `add` → extract const (`Add`)
- L52: `depends-on` → extract const (`DependsOn`)
- L63: `remove` → extract const (`Remove`)
- L81: `clear` → extract const (`Clear`)
- L148: `issue` → extract const (`Issue`)
- L150: `status` → extract const (import where used) (`FieldStatus`)
- L233: `num` → extract const (import where used) (`FieldNum`)
- L264: `state` → extract const (import where used) (`FieldState`)
- L265: `title` → extract const (import where used) (`FieldTitle`)

**commands/issue/deps_test.go** (2)
- L38: `depends-on` → extract const (`DependsOn`)
- L47: `issue` → extract const (`Issue`)

**commands/issue/issue.go** (1)
- L11: `issue` → extract const (`Issue`)

**commands/issue/label.go** (5)
- L19: `label` → extract const (`Label`)
- L26: `add` → extract const (`Add`)
- L30: `remove` → extract const (`Remove`)
- L34: `set` → extract const (`Set`)
- L119: `success` → extract const (import where used) (`FieldSuccess`)

**commands/issue/label_test.go** (4)
- L71: `bug` → test-local const (`testBug`)
- L72: `enhancement` → test-local const (`testEnhancement`)
- L73: `ready-to-merge` → test-local const (`testReadyToMerge`)
- L376: `wontfix` → test-local const (`testWontfix`)

**commands/issue/list.go** (3)
- L30: `state` → extract const (import where used) (`FieldState`)
- L32: `open` → extract const (`Open`)
- L45: `label` → extract const (`Label`)

**commands/issue/list_test.go** (6)
- L25: `feature` → test-local const (`testFeature`)
- L28: `bug` → test-local const (`testBug`)
- L48: `priority` → test-local const (`testPriority`)
- L173: `bob` → test-local const (`testBob`)
- L176: `alice` → test-local const (`testAlice`)
- L185: `charlie` → test-local const (`testCharlie`)

**commands/issue/milestone.go** (3)
- L29: `set` → extract const (`Set`)
- L31: `<issue-number>` → extract const (`ArgsIssueNumber`)
- L42: `clear` → extract const (`Clear`)

**commands/issue/milestone_test.go** (3)
- L37: `Test` → test-local const (`testTest`)
- L38: `v1.0` → test-local const (`testV10`)
- L80: `update issue error` → test-local const (`testUpdateIssueError`)

**commands/issue/pin.go** (3)
- L27: `set` → extract const (`Set`)
- L29: `<issue-number>` → extract const (`ArgsIssueNumber`)
- L37: `clear` → extract const (`Clear`)

**commands/issue/reopen.go** (9)
- L17: `open` → extract const (`Open`)
- L19: `<issue-number>` → extract const (`ArgsIssueNumber`)
- L23: `comment` → extract const (`Comment`)
- L70: `status` → extract const (import where used) (`FieldStatus`)
- L71: `action` → extract const (`Action`)
- L72: `num` → extract const (import where used) (`FieldNum`)
- L73: `title` → extract const (import where used) (`FieldTitle`)
- L74: `state` → extract const (import where used) (`FieldState`)
- L75: `message` → extract const (`Message`)

**commands/issue/reopen_test.go** (2)
- L40: `Test Issue` → test-local const (`testTestIssue`)
- L84: `update issue error` → test-local const (`testUpdateIssueError`)

**commands/issue/update.go** (9)
- L19: `<issue-number>` → extract const (`ArgsIssueNumber`)
- L23: `title` → extract const (import where used) (`FieldTitle`)
- L27: `body` → extract const (import where used) (`FieldBody`)
- L31: `assignee` → extract const (import where used) (`FieldAssignee`)
- L76: `status` → extract const (import where used) (`FieldStatus`)
- L77: `action` → extract const (`Action`)
- L78: `num` → extract const (import where used) (`FieldNum`)
- L80: `state` → extract const (import where used) (`FieldState`)
- L81: `message` → extract const (`Message`)

**commands/issue/update_test.go** (6)
- L34: `New Title` → test-local const (`testNewTitle`)
- L40: `open` → extract const (`Open`)
- L50: `New body` → test-local const (`testNewBody`)
- L55: `Test` → test-local const (`testTest`)
- L66: `alice` → test-local const (`testAlice`)
- L81: `bob` → test-local const (`testBob`)

**commands/issue/view.go** (1)
- L18: `<issue-number>` → extract const (`ArgsIssueNumber`)

**commands/issue/view_test.go** (5)
- L48: `Test Issue` → test-local const (`testTestIssue`)
- L50: `Test body` → test-local const (`testTestBody`)
- L51: `testuser` → test-local const (`testTestuser`)
- L143: `bug` → test-local const (`testBug`)
- L144: `priority` → test-local const (`testPriority`)

**commands/milestone/create.go** (1)
- L23: `state` → extract const (import where used) (`FieldState`)

**commands/milestone/create_test.go** (1)
- L33: `v1.0` → test-local const (`testV10`)

**commands/milestone/delete.go** (1)
- L19: `<milestone-id-or-name>` → extract const (`ArgsMilestoneIdOrName`)

**commands/milestone/helpers_test.go** (1)
- L99: `v1.0` → test-local const (`testV10`)

**commands/milestone/issues.go** (2)
- L22: `<milestone-id-or-name>` → extract const (`ArgsMilestoneIdOrName`)
- L29: `state` → extract const (import where used) (`FieldState`)

**commands/milestone/issues_test.go** (2)
- L26: `state` → extract const (import where used) (`FieldState`)
- L42: `v1.0` → test-local const (`testV10`)

**commands/milestone/list.go** (1)
- L27: `state` → extract const (import where used) (`FieldState`)

**commands/milestone/update.go** (2)
- L20: `<milestone-id-or-name>` → extract const (`ArgsMilestoneIdOrName`)
- L25: `state` → extract const (import where used) (`FieldState`)

**commands/milestone/update_delete_test.go** (1)
- L55: `New Title` → test-local const (`testNewTitle`)

**commands/milestone/view.go** (1)
- L18: `<milestone-id-or-name>` → extract const (`ArgsMilestoneIdOrName`)

**commands/org/actions.go** (2)
- L51: `<org>` → extract const (`ArgsOrg`)
- L83: `<org> <name>` → extract const (`ArgsOrgName`)

**commands/org/actions_runners.go** (2)
- L28: `list` → extract const (`List`)
- L31: `<org>` → extract const (`ArgsOrg`)

**commands/org/actions_test.go** (1)
- L273: `linux` → test-local const (`testLinux`)

**commands/org/list.go** (1)
- L16: `list` → extract const (`List`)

**commands/org/members.go** (2)
- L16: `members` → extract const (`Members`)
- L19: `<org>` → extract const (`ArgsOrg`)

**commands/org/org.go** (1)
- L40: `<org>` → extract const (`ArgsOrg`)

**commands/org/repos.go** (1)
- L19: `<org>` → extract const (`ArgsOrg`)

**commands/org/teams.go** (3)
- L29: `list` → extract const (`List`)
- L32: `<org>` → extract const (`ArgsOrg`)
- L39: `members` → extract const (`Members`)

**commands/org/teams_test.go** (1)
- L21: `list` → extract const (`List`)

**commands/pr/close.go** (5)
- L19: `<pr-number>` → extract const (`ArgsPrNumber`)
- L23: `comment` → extract const (`Comment`)
- L70: `success` → extract const (import where used) (`FieldSuccess`)
- L73: `title` → extract const (import where used) (`FieldTitle`)
- L74: `state` → extract const (import where used) (`FieldState`)

**commands/pr/close_test.go** (2)
- L45: `Fix bug` → test-local const (`testFixBug`)
- L51: `Closing this` → test-local const (`testClosingThis`)

**commands/pr/comment.go** (3)
- L16: `comment` → extract const (`Comment`)
- L18: `<pr-number>` → extract const (`ArgsPrNumber`)
- L22: `body` → extract const (import where used) (`FieldBody`)

**commands/pr/comment_test.go** (1)
- L39: `Looks good to me` → test-local const (`testLooksGoodToMe`)

**commands/pr/create.go** (3)
- L23: `title` → extract const (import where used) (`FieldTitle`)
- L28: `body` → extract const (import where used) (`FieldBody`)
- L39: `main` → extract const (`Main`)

**commands/pr/create_test.go** (1)
- L28: `bug` → test-local const (`testBug`)

**commands/pr/inspect.go** (3)
- L21: `limit` → extract const (`Limit`)
- L26: `page` → extract const (`Page`)
- L38: `<pr-number>` → extract const (`ArgsPrNumber`)

**commands/pr/inspect_test.go** (2)
- L193: `approved` → test-local const (`testApproved`)
- L194: `pending` → test-local const (`testPending`)

**commands/pr/label.go** (2)
- L30: `remove` → extract const (`Remove`)
- L119: `success` → extract const (import where used) (`FieldSuccess`)

**commands/pr/label_test.go** (4)
- L71: `bug` → test-local const (`testBug`)
- L72: `enhancement` → test-local const (`testEnhancement`)
- L73: `ready-to-merge` → test-local const (`testReadyToMerge`)
- L349: `wontfix` → test-local const (`testWontfix`)

**commands/pr/list.go** (4)
- L30: `state` → extract const (import where used) (`FieldState`)
- L32: `open` → extract const (`Open`)
- L35: `limit` → extract const (`Limit`)
- L40: `page` → extract const (`Page`)

**commands/pr/list_test.go** (3)
- L21: `bug` → test-local const (`testBug`)
- L24: `ready-to-review` → test-local const (`testReadyToReview`)
- L33: `merged` → test-local const (`testMerged`)

**commands/pr/merge.go** (2)
- L21: `<pr-number>` → extract const (`ArgsPrNumber`)
- L41: `comment` → extract const (`Comment`)

**commands/pr/merge_test.go** (2)
- L243: `delete branch fails but merge succeeds with warning` → test-local const (`testDeleteBranchFailsButMergeSucceedsWithWarning`)
- L291: `feature-branch` → test-local const (`testFeatureBranch`)

**commands/pr/review.go** (6)
- L35: `<pr-number>` → extract const (`ArgsPrNumber`)
- L48: `comment` → extract const (`Comment`)
- L49: `body` → extract const (import where used) (`FieldBody`)
- L63: `remove` → extract const (`Remove`)
- L248: `approve` → extract const (`Approve`)
- L250: `request-changes` → extract const (`RequestChanges`)

**commands/pr/review_test.go** (6)
- L27: `approve` → extract const (`Approve`)
- L28: `approved` → test-local const (`testApproved`)
- L30: `request-changes` → extract const (`RequestChanges`)
- L31: `request_changes` → test-local const (`testRequestChanges`)
- L33: `comment` → extract const (`Comment`)
- L168: `user1` → test-local const (`testUser1`)

**commands/pr/update.go** (5)
- L19: `<pr-number>` → extract const (`ArgsPrNumber`)
- L23: `title` → extract const (import where used) (`FieldTitle`)
- L24: `New title` → extract const (`NewTitle`)
- L27: `body` → extract const (import where used) (`FieldBody`)
- L31: `state` → extract const (import where used) (`FieldState`)

**commands/pr/update_test.go** (4)
- L38: `page` → extract const (`Page`)
- L39: `limit` → extract const (`Limit`)
- L63: `New title` → extract const (`NewTitle`)
- L111: `open` → extract const (`Open`)

**commands/pr/view.go** (1)
- L18: `<pr-number>` → extract const (`ArgsPrNumber`)

**commands/pr/view_test.go** (4)
- L24: `feature-branch` → test-local const (`testFeatureBranch`)
- L25: `main` → extract const (`Main`)
- L37: `pending` → test-local const (`testPending`)
- L141: `approved` → test-local const (`testApproved`)

**commands/release/create.go** (6)
- L20: `tag` → extract const (`Tag`)
- L21: `title` → extract const (import where used) (`FieldTitle`)
- L22: `body` → extract const (import where used) (`FieldBody`)
- L23: `target` → extract const (import where used) (`FieldTarget`)
- L24: `draft` → extract const (import where used) (`FieldDraft`)
- L25: `prerelease` → extract const (import where used) (`FieldPrerelease`)

**commands/release/create_test.go** (1)
- L35: `v1.0.0` → test-local const (`testV100`)

**commands/release/edge_cases_test.go** (1)
- L252: `v1.0.0` → test-local const (`testV100`)

**commands/release/error_paths_test.go** (1)
- L96: `v1.0.0` → test-local const (`testV100`)

**commands/release/helpers_test.go** (1)
- L52: `title` → extract const (import where used) (`FieldTitle`)

**commands/release/update.go** (6)
- L23: `tag` → extract const (`Tag`)
- L24: `title` → extract const (import where used) (`FieldTitle`)
- L25: `body` → extract const (import where used) (`FieldBody`)
- L26: `target` → extract const (import where used) (`FieldTarget`)
- L27: `draft` → extract const (import where used) (`FieldDraft`)
- L28: `prerelease` → extract const (import where used) (`FieldPrerelease`)

**commands/release/view_test.go** (1)
- L27: `body` → extract const (import where used) (`FieldBody`)

**commands/repo/collaborators.go** (2)
- L30: `list` → extract const (`List`)
- L43: `add` → extract const (`Add`)

**commands/repo/create.go** (2)
- L20: `name` → extract const (import where used) (`FieldName`)
- L25: `description` → extract const (import where used) (`FieldDescription`)

**commands/repo/delete.go** (1)
- L20: `delete` → extract const (`Delete`)

**commands/repo/labels.go** (4)
- L30: `list` → extract const (`List`)
- L49: `name` → extract const (import where used) (`FieldName`)
- L51: `description` → extract const (import where used) (`FieldDescription`)
- L75: `delete` → extract const (`Delete`)

**commands/repo/labels_test.go** (1)
- L49: `bug` → test-local const (`testBug`)

**commands/repo/list.go** (1)
- L19: `list` → extract const (`List`)

**commands/repo/notes.go** (1)
- L27: `add` → extract const (`Add`)

**commands/repo/topics.go** (3)
- L17: `topics` → extract const (`Topics`)
- L31: `list` → extract const (`List`)
- L44: `add` → extract const (`Add`)

**commands/user/actions.go** (1)
- L89: `<name>` → extract const (`ArgsName`)

**commands/user/actions_test.go** (5)
- L27: `returns error on service failure` → test-local const (`testReturnsErrorOnServiceFailure`)
- L71: `my-secret` → test-local const (`testMySecret`)
- L223: `my-var` → test-local const (`testMyVar`)
- L437: `linux` → test-local const (`testLinux`)
- L443: `x64` → test-local const (`testX64`)

**commands/user/user.go** (1)
- L34: `<username>` → extract const (`ArgsUsername`)

**commands/user/user_test.go** (2)
- L38: `testuser` → test-local const (`testTestuser`)
- L45: `returns error on service failure` → test-local const (`testReturnsErrorOnServiceFailure`)

**commands/wiki/create_test.go** (3)
- L24: `NewPage` → test-local const (`testNewpage`)
- L33: `returns error on service failure` → test-local const (`testReturnsErrorOnServiceFailure`)
- L54: `Page-With-Special_Chars.123` → test-local const (`testPageWithSpecialChars123`)

**commands/wiki/list_test.go** (1)
- L31: `returns error on service failure` → test-local const (`testReturnsErrorOnServiceFailure`)

**commands/wiki/update.go** (1)
- L20: `<page-name>` → extract const (`ArgsPageName`)

**commands/wiki/update_test.go** (2)
- L24: `UpdatedTitle` → test-local const (`testUpdatedtitle`)
- L33: `returns error on service failure` → test-local const (`testReturnsErrorOnServiceFailure`)

**commands/wiki/wiki.go** (1)
- L34: `<page-name>` → extract const (`ArgsPageName`)

**commands/wiki/wiki_test.go** (3)
- L38: `PageName` → test-local const (`testPagename`)
- L45: `returns error on service failure` → test-local const (`testReturnsErrorOnServiceFailure`)
- L54: `Page-With-Special_Chars.123` → test-local const (`testPageWithSpecialChars123`)

**internal/auth/service_extra_test.go** (1)
- L36: `unsupported protocol scheme` → test-local const (`testUnsupportedProtocolScheme`)

**internal/config/file_test.go** (1)
- L22: `https://git.example.com` → test-local const (`testHttpsGitExampleCom`)

**internal/config/service.go** (1)
- L110: `text` → extract const (`Text`)

**internal/config/service_test.go** (3)
- L37: `https://forgejo.example.com` → test-local const (`testHttpsForgejoExampleCom`)
- L38: `test-token` → test-local const (`testTestToken`)
- L42: `text` → extract const (`Text`)

**internal/forgejo/service_test.go** (16)
- L75: `Test Issue` → test-local const (`testTestIssue`)
- L91: `New Issue` → test-local const (`testNewIssue`)
- L109: `Updated Issue` → test-local const (`testUpdatedIssue`)
- L153: `New Comment` → test-local const (`testNewComment`)
- L191: `bug` → test-local const (`testBug`)
- L192: `feature` → test-local const (`testFeature`)
- L335: `Test PR` → test-local const (`testTestPr`)
- L351: `New PR` → test-local const (`testNewPr`)
- L369: `Updated PR` → test-local const (`testUpdatedPr`)
- L409: `test-repo` → test-local const (`testTestRepo`)
- L444: `new-repo` → test-local const (`testNewRepo`)
- L506: `feature-branch` → test-local const (`testFeatureBranch`)
- L543: `testuser` → test-local const (`testTestuser`)
- L1588: `v2.0` → test-local const (`testV20`)
- L2346: `NEW_SECRET` → test-local const (`testNewSecret`)
- L2347: `secretvalue` → test-local const (`testSecretvalue`)

**internal/hint/service.go** (1)
- L117: `issue create` → extract const (`IssueCreate`)

**internal/hint/service_test.go** (5)
- L186: `test` → test-local const (`testTest`)
- L255: `issue create` → extract const (`IssueCreate`)
- L260: `pr create` → test-local const (`testPrCreate`)
- L285: `unknown` → test-local const (`testUnknown`)
- L395: `don't have write access` → test-local const (`testDonTHaveWriteAccess`)

**internal/output/action_runners.go** (4)
- L72: `name` → extract const (import where used) (`FieldName`)
- L74: `status` → extract const (import where used) (`FieldStatus`)
- L80: `version` → extract const (import where used) (`FieldVersion`)
- L128: `Labels` → extract const (import where used) (`HeaderLabels`)

**internal/output/action_runners_test.go** (19)
- L24: `active` → test-local const (`testActive`)
- L25: `offline` → test-local const (`testOffline`)
- L30: `empty list` → test-local const (`testEmptyList`)
- L72: `full runner view` → test-local const (`testFullRunnerView`)
- L75: `prod-runner` → test-local const (`testProdRunner`)
- L77: `amd64` → test-local const (`testAmd64`)
- L78: `v2.300.0` → test-local const (`testV23000`)
- L79: `Production runner` → test-local const (`testProductionRunner`)
- L80: `abc-123-def` → test-local const (`testAbc123Def`)
- L104: `minimal runner` → test-local const (`testMinimalRunner`)
- L107: `basic` → test-local const (`testBasic`)
- L108: `idle` → test-local const (`testIdle`)
- L248: `prod` → test-local const (`testProd`)
- L251: `v2.0.0` → test-local const (`testV200`)
- L253: `status` → extract const (import where used) (`FieldStatus`)
- L262: `windows` → test-local const (`testWindows`)
- L265: `labels` → extract const (import where used) (`FieldLabels`)
- L277: `version` → extract const (import where used) (`FieldVersion`)
- L324: `v2.0` → test-local const (`testV20`)

**internal/output/action_runs.go** (1)
- L82: `status` → extract const (import where used) (`FieldStatus`)

**internal/output/action_runs_test.go** (13)
- L24: `ci.yml` → test-local const (`testCiYml`)
- L25: `Test` → test-local const (`testTest`)
- L30: `empty list` → test-local const (`testEmptyList`)
- L72: `full run view` → test-local const (`testFullRunView`)
- L75: `CI Pipeline` → test-local const (`testCiPipeline`)
- L79: `abc123` → test-local const (`testAbc123`)
- L80: `testuser` → test-local const (`testTestuser`)
- L81: `1m30s` → test-local const (`test1m30s`)
- L90: `minimal run view` → test-local const (`testMinimalRunView`)
- L146: `push` → test-local const (`testPush`)
- L172: `num` → extract const (import where used) (`FieldNum`)
- L181: `prod` → test-local const (`testProd`)
- L247: `user1` → test-local const (`testUser1`)

**internal/output/fields.go** (8)
- L13: `num` → extract const (import where used) (`FieldNum`)
- L14: `Title` → extract const (import where used) (`HeaderTitle`)
- L15: `State` → extract const (import where used) (`HeaderState`)
- L16: `author` → extract const (import where used) (`FieldAuthor`)
- L17: `Labels` → extract const (import where used) (`HeaderLabels`)
- L18: `body` → extract const (import where used) (`FieldBody`)
- L26: `mergeable` → extract const (import where used) (`FieldMergeable`)
- L27: `assignee` → extract const (import where used) (`FieldAssignee`)

**internal/output/fields_test.go** (8)
- L12: `open` → extract const (`Open`)
- L22: `num` → extract const (import where used) (`FieldNum`)
- L31: `state` → extract const (import where used) (`FieldState`)
- L42: `author` → extract const (import where used) (`FieldAuthor`)
- L79: `bug` → test-local const (`testBug`)
- L80: `closed` → test-local const (`testClosed`)
- L111: `mergeable` → extract const (import where used) (`FieldMergeable`)
- L130: `assignee` → extract const (import where used) (`FieldAssignee`)

**internal/output/formats_test.go** (7)
- L30: `Bug` → test-local const (`testBug`)
- L82: `num` → extract const (import where used) (`FieldNum`)
- L137: `simple table` → test-local const (`testSimpleTable`)
- L138: `Name` → test-local const (`testName`)
- L141: `Feature` → test-local const (`testFeature`)
- L152: `Title` → extract const (import where used) (`HeaderTitle`)
- L162: `empty rows` → test-local const (`testEmptyRows`)

**internal/output/minimal.go** (5)
- L12: `num` → extract const (import where used) (`FieldNum`)
- L13: `title` → extract const (import where used) (`FieldTitle`)
- L14: `state` → extract const (import where used) (`FieldState`)
- L15: `labels` → extract const (import where used) (`FieldLabels`)
- L25: `mergeable` → extract const (import where used) (`FieldMergeable`)

**internal/output/minimal_test.go** (4)
- L26: `Bug report` → test-local const (`testBugReport`)
- L42: `Feature request` → test-local const (`testFeatureRequest`)
- L45: `enhancement` → test-local const (`testEnhancement`)
- L138: `bug` → test-local const (`testBug`)

**internal/output/print_types.go** (6)
- L12: `full_name` → extract const (import where used) (`FieldFullName`)
- L13: `can_merge` → extract const (import where used) (`FieldCanMerge`)
- L14: `closed_issues` → extract const (import where used) (`FieldClosedIssues`)
- L15: `draft` → extract const (import where used) (`FieldDraft`)
- L16: `color` → extract const (import where used) (`FieldColor`)
- L112: `author` → extract const (import where used) (`FieldAuthor`)

**internal/output/print_types_test.go** (18)
- L23: `owner/repo1` → test-local const (`testOwnerRepo1`)
- L24: `owner/repo2` → test-local const (`testOwnerRepo2`)
- L29: `empty list` → test-local const (`testEmptyList`)
- L48: `main` → extract const (`Main`)
- L89: `develop` → test-local const (`testDevelop`)
- L110: `abc123` → test-local const (`testAbc123`)
- L148: `open` → extract const (`Open`)
- L149: `closed` → test-local const (`testClosed`)
- L208: `Version 1.0` → test-local const (`testVersion10`)
- L209: `Version 2.0` → test-local const (`testVersion20`)
- L271: `#ff0000` → test-local const (`testFf0000`)
- L272: `#00ff00` → test-local const (`test00ff00`)
- L333: `false` → test-local const (`testFalse`)
- L334: `true` → test-local const (`testTrue`)
- L370: `can_merge` → extract const (import where used) (`FieldCanMerge`)
- L402: `closed_issues` → extract const (import where used) (`FieldClosedIssues`)
- L434: `draft` → extract const (import where used) (`FieldDraft`)
- L466: `color` → extract const (import where used) (`FieldColor`)

**internal/output/render_test.go** (9)
- L23: `Bug` → test-local const (`testBug`)
- L24: `Feature` → test-local const (`testFeature`)
- L43: `empty rows` → test-local const (`testEmptyRows`)
- L57: `bug` → test-local const (`testBug`)
- L58: `feature` → test-local const (`testFeature`)
- L87: `enhancement` → test-local const (`testEnhancement`)
- L185: `num` → extract const (import where used) (`FieldNum`)
- L341: `simple table` → test-local const (`testSimpleTable`)
- L342: `Name` → test-local const (`testName`)

**internal/output/service.go** (7)
- L123: `auto` → extract const (import where used) (`FieldAuto`)
- L200: `state` → extract const (import where used) (`FieldState`)
- L202: `author` → extract const (import where used) (`FieldAuthor`)
- L206: `labels` → extract const (import where used) (`FieldLabels`)
- L267: `status` → extract const (import where used) (`FieldStatus`)
- L398: `mergeable` → extract const (import where used) (`FieldMergeable`)
- L400: `assignee` → extract const (import where used) (`FieldAssignee`)

**internal/output/service_test.go** (4)
- L117: `success` → extract const (import where used) (`FieldSuccess`)
- L150: `labels` → extract const (import where used) (`FieldLabels`)
- L155: `state` → extract const (import where used) (`FieldState`)
- L172: `bug` → test-local const (`testBug`)

**internal/shared/action_runs_test.go** (1)
- L18: `main` → extract const (`Main`)

**internal/shared/bulk_test.go** (1)
- L143: `bug` → test-local const (`testBug`)

**internal/shared/errors_test.go** (5)
- L39: `list` → extract const (`List`)
- L40: `repo` → extract const (`Repo`)
- L91: `open` → extract const (`Open`)
- L92: `closed` → test-local const (`testClosed`)
- L135: `merge` → test-local const (`testMerge`)

**internal/shared/label_test.go** (3)
- L18: `bug` → test-local const (`testBug`)
- L19: `enhancement` → test-local const (`testEnhancement`)
- L20: `ready-to-merge` → test-local const (`testReadyToMerge`)

**internal/shared/listitems_test.go** (6)
- L22: `main` → extract const (`Main`)
- L24: `owner` → test-local const (`testOwner`)
- L127: `v2.0` → test-local const (`testV20`)
- L128: `closed` → test-local const (`testClosed`)
- L192: `bug` → test-local const (`testBug`)
- L226: `enhancement` → test-local const (`testEnhancement`)

**internal/shared/parse.go** (3)
- L93: `close` → extract const (`Close`)
- L95: `list` → extract const (`List`)
- L96: `resource` → extract const (`Resource`)

**internal/shared/parse_test.go** (6)
- L107: `view` → test-local const (`testView`)
- L112: `close` → extract const (`Close`)
- L117: `comment` → extract const (`Comment`)
- L122: `merge` → test-local const (`testMerge`)
- L127: `list` → extract const (`List`)
- L128: `resource` → extract const (`Resource`)

**internal/shared/repo.go** (1)
- L24: `repo` → extract const (`Repo`)

**internal/shared/repo_test.go** (3)
- L21: `owner` → test-local const (`testOwner`)
- L22: `repo` → extract const (`Repo`)
- L52: `invalid repository format` → test-local const (`testInvalidRepositoryFormat`)

**internal/shared/utils_test.go** (1)
- L12: `bug` → test-local const (`testBug`)
