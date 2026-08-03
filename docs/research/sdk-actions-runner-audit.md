# forgejo-sdk Actions / Runner / Workflow API Audit

**Date:** 2026-07-14
**Scope:** `codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2` (path: `/home/denkhaus/dev/gomodules/forgejo-sdk/forgejo`)
**Purpose:** Foundational research for the forgejo-cli wayfinder map. Inventory every exported `Client` method in the Actions/Runner/Workflow space, gap-analyze against the current CLI, and pin down how run **logs** are (or are not) exposed.
**Mode:** RESEARCH ONLY — nothing implemented.

> All signatures below are verbatim from `grep -nE '^func \(c \*Client\)'`. Models live in the SDK's `models` subpackage (`forgejo/models/*.go`), not the top-level package.

---

## 1. Client method inventory by scope

### 1.1 REPO scope (20 methods)

**File `repo_action.go` — repo action secrets (4):**
| Line | Signature | Purpose |
|---|---|---|
| 27 | `ListRepoActionSecret(user, repo string, opt ListRepoActionSecretOption) ([]*models.Secret, *Response, error)` | List repo-scoped action secrets (paginated) |
| 43 | `CreateRepoActionSecret(user, repo string, opt CreateSecretOption) (*Response, error)` | Create/encrypt a repo action secret |
| 81 | `UpdateRepoActionSecret(owner, repo, name string, opt UpdateRepoActionSecretOption) (*Response, error)` | Update an existing repo action secret |
| 122 | `DeleteRepoActionSecret(owner, repo, name string) (*Response, error)` | Delete a repo action secret |

**File `repo_action_variable.go` — repo action variables (5):**
| Line | Signature | Purpose |
|---|---|---|
| 25 | `ListRepoActionVariables(owner, repo string, opt ListRepoActionVariablesOption) ([]*models.ActionVariable, *Response, error)` | List repo action variables (paginated) |
| 39 | `CreateRepoActionVariable(owner, repo, name string, opt models.CreateVariableOption) (*Response, error)` | Create a repo action variable |
| 47 | `GetRepoActionVariable(owner, repo, name string) (*models.ActionVariable, *Response, error)` | Get a single repo action variable |
| 58 | `UpdateRepoActionVariable(owner, repo, name string, opt models.UpdateVariableOption) (*Response, error)` | Update a repo action variable |
| 66 | `DeleteRepoActionVariable(owner, repo, name string) (*Response, error)` | Delete a repo action variable |

**File `repo_action_runner.go` — repo runs / tasks / jobs / runners (10):**
| Line | Signature | Purpose |
|---|---|---|
| 31 | `ListActionRuns(owner, repo string, opt ListActionRunsOption) ([]*models.ActionRun, *Response, error)` | List workflow runs for a repo |
| 63 | `GetActionRun(owner, repo string, runID int64) (*models.ActionRun, *Response, error)` | Get a single workflow run by ID |
| 78 | `ListActionTasks(owner, repo string, opt ListActionTasksOption) ([]*models.ActionTask, *Response, error)` | List action tasks for a repo/run |
| 97 | `SearchRunnerJobs(owner, repo string, opt SearchRunnerJobsOption) ([]*models.ActionRunJob, *Response, error)` | Search run jobs in a repo |
| 131 | `ListRunnerJobs(owner, repo string, opt ListRunnerJobsOption) ([]*models.ActionRunJob, *Response, error)` | List run jobs in a repo |
| 147 | `GetRepoRunnerRegistrationToken(owner, repo string) (*models.RegistrationToken, *Response, error)` | Get a registration token for repo runners |
| 157 | `ListRepoRunners(owner, repo string, opt ListActionRunnersOption) ([]*models.ActionRunner, *Response, error)` | List runners registered to a repo |
| 170 | `GetRepoRunner(owner, repo string, runnerID int64) (*models.ActionRunner, *Response, error)` | Get a single repo runner |
| 182 | `RegisterRepoRunner(owner, repo string, opt models.RegisterRunnerOptions) (*models.RegisterRunnerResponse, *Response, error)` | Register a runner to a repo |
| 199 | `DeleteRepoRunner(owner, repo string, runnerID int64) (*Response, error)` | Delete a repo runner |

**File `repo_workflow.go` — workflow dispatch (1):**
| Line | Signature | Purpose |
|---|---|---|
| 25 | `WorkflowDispatch(owner, repo, workflowFilename string, opt WorkflowDispatchOption) (*models.ActionRun, *Response, error)` | Trigger a workflow (`workflow_dispatch` event); returns the created `ActionRun` |

### 1.2 ORG scope (15 methods)

**File `org_action.go` — org action secrets (4):**
| Line | Signature |
|---|---|
| 27 | `ListOrgActionSecret(org string, opt ListOrgActionSecretOption) ([]*models.Secret, *Response, error)` |
| 64 | `CreateOrgActionSecret(org string, opt CreateSecretOption) (*Response, error)` |
| 102 | `UpdateOrgActionSecret(org, name string, opt UpdateOrgActionSecretOption) (*Response, error)` |
| 143 | `DeleteOrgActionSecret(org, name string) (*Response, error)` |

**File `org_action_variable.go` — org action variables (5):**
| Line | Signature |
|---|---|
| 29 | `ListOrgActionVariables(org string, opt ListOrgActionVariablesOption) ([]*models.ActionVariable, *Response, error)` |
| 43 | `CreateOrgActionVariable(org, name string, opt models.CreateVariableOption) (*Response, error)` |
| 51 | `GetOrgActionVariable(org, name string) (*models.ActionVariable, *Response, error)` |
| 62 | `UpdateOrgActionVariable(org, name string, opt models.UpdateVariableOption) (*Response, error)` |
| 70 | `DeleteOrgActionVariable(org, name string) (*Response, error)` |

**File `org_action_runner.go` — org runners + jobs (6):**
| Line | Signature |
|---|---|
| 24 | `SearchOrgRunnerJobs(org string, opt SearchOrgRunnerJobsOption) ([]*models.ActionRunJob, *Response, error)` |
| 53 | `GetOrgRunnerRegistrationToken(org string) (*models.RegistrationToken, *Response, error)` |
| 63 | `ListOrgRunners(org string, opt ListActionRunnersOption) ([]*models.ActionRunner, *Response, error)` |
| 76 | `GetOrgRunner(org string, runnerID int64) (*models.ActionRunner, *Response, error)` |
| 88 | `RegisterOrgRunner(org string, opt models.RegisterRunnerOptions) (*models.RegisterRunnerResponse, *Response, error)` |
| 105 | `DeleteOrgRunner(org string, runnerID int64) (*Response, error)` |

### 1.3 USER scope (15 methods)

**File `user_action.go` — user action secrets (4):**
| Line | Signature |
|---|---|
| 27 | `ListUserActionSecret(opt ListUserActionSecretOption) ([]*models.Secret, *Response, error)` |
| 38 | `CreateUserActionSecret(opt CreateSecretOption) (*Response, error)` |
| 75 | `UpdateUserActionSecret(name string, opt UpdateUserActionSecretOption) (*Response, error)` |
| 116 | `DeleteUserActionSecret(name string) (*Response, error)` |

**File `user_action_variable.go` — user action variables (5):**
| Line | Signature |
|---|---|
| 25 | `ListUserActionVariables(opt ListUserActionVariablesOption) ([]*models.ActionVariable, *Response, error)` |
| 36 | `CreateUserActionVariable(name string, opt models.CreateVariableOption) (*Response, error)` |
| 44 | `GetUserActionVariable(name string) (*models.ActionVariable, *Response, error)` |
| 55 | `UpdateUserActionVariable(name string, opt models.UpdateVariableOption) (*Response, error)` |
| 63 | `DeleteUserActionVariable(name string) (*Response, error)` |

**File `user_action_runner.go` + `user_action_runner_token.go` — user runners + jobs + token (6):**
| Line | Signature |
|---|---|
| 13 (`..._token.go`) | `GetMyRunnerRegistrationToken() (*models.RegistrationToken, *Response, error)` |
| 24 | `SearchUserRunnerJobs(opt SearchUserRunnerJobsOption) ([]*models.ActionRunJob, *Response, error)` |
| 50 | `ListUserRunners(opt ListActionRunnersOption) ([]*models.ActionRunner, *Response, error)` |
| 60 | `GetUserRunner(runnerID int64) (*models.ActionRunner, *Response, error)` |
| 69 | `RegisterUserRunner(opt models.RegisterRunnerOptions) (*models.RegisterRunnerResponse, *Response, error)` |
| 83 | `DeleteUserRunner(runnerID int64) (*Response, error)` |

### 1.4 ADMIN scope (7 methods)

**File `admin_action_runner.go` — admin runners (5):**
| Line | Signature |
|---|---|
| 23 | `GetAdminRunnerRegistrationToken() (*models.RegistrationToken, *Response, error)` |
| 30 | `ListAdminRunners(opt ListActionRunnersOption) ([]*models.ActionRunner, *Response, error)` |
| 40 | `GetAdminRunner(runnerID int64) (*models.ActionRunner, *Response, error)` |
| 50 | `RegisterAdminRunner(opt models.RegisterRunnerOptions) (*models.RegisterRunnerResponse, *Response, error)` |
| 64 | `DeleteAdminRunner(runnerID int64) (*Response, error)` |

**File `admin_runner_jobs.go` — admin jobs (2):**
| Line | Signature |
|---|---|
| 19 | `AdminGetActionRunJobs(opt AdminSearchActionRunJobsOption) ([]*models.ActionRunJob, *Response, error)` |
| 29 | `AdminSearchRunJobs(opt AdminSearchActionRunJobsOption) ([]*models.ActionRunJob, *Response, error)` |

**Total exported Client methods audited: 57** (Repo 20 + Org 15 + User 15 + Admin 7).

---

## 2. Relevant models (data shapes)

All in `forgejo/models/`:
- `action_run.go` → `ActionRun`
- `action_run_job.go` → `ActionRunJob`
- `action_runner.go` → `ActionRunner`
- `action_task.go` → `ActionTask`; `action_task_response.go` → `ActionTaskResponse`
- `action_variable.go` → `ActionVariable`
- `secret.go` → `Secret`; `create_or_update_secret_option.go` → `CreateSecretOption` / `UpdateRepoActionSecretOption` etc.
- `create_variable_option.go` → `CreateVariableOption`; `update_variable_option.go` → `UpdateVariableOption`
- `dispatch_workflow_option.go` → `WorkflowDispatchOption`; `dispatch_workflow_run.go`
- `list_action_run_response.go` → `ListActionRunResponse`
- `register_runner_options.go` → `RegisterRunnerOptions`; `register_runner_response.go` → `RegisterRunnerResponse`
- `RegistrationToken` lives alongside the runner model types (returned by the four `*RunnerRegistrationToken` methods).

---

## 3. SCOPE × CAPABILITY matrix vs forgejo-cli

Cell format: `CLI/SDK` (CLI methods wired / SDK methods available). `DONE` = fully wired, `PARTIAL` = some wired, `MISSING` = none wired.

| Capability | Repo | Org | User | Admin |
|---|---|---|---|---|
| **Secrets** (list/get/create/update/delete) | PARTIAL 3/4 (no `Update`) | MISSING 0/4 | MISSING 0/4 | n/a (0) |
| **Variables** (list/get/create/update/delete) | MISSING 0/5 | MISSING 0/5 | MISSING 0/5 | n/a (0) |
| **Runners** (list/get/register/delete) | MISSING 0/4 | MISSING 0/4 | MISSING 0/4 | MISSING 0/4 |
| **Runner Registration Token** | MISSING 0/1 | MISSING 0/1 | MISSING 0/1 | MISSING 0/1 |
| **Workflow Runs** (list/get) | MISSING 0/2 | n/a (0) | n/a (0) | n/a (0) |
| **Action Tasks** (list) | MISSING 0/1 | n/a (0) | n/a (0) | n/a (0) |
| **Run Jobs** (search/list) | MISSING 0/2 | MISSING 0/1 | MISSING 0/1 | MISSING 0/2 |
| **Workflow Dispatch** | MISSING 0/1 | n/a (0) | n/a (0) | n/a (0) |
| **Run Logs** | **IMPOSSIBLE** (no SDK method) | IMPOSSIBLE | IMPOSSIBLE | IMPOSSIBLE |

**CLI currently wired (3 total, all in `internal/shared/interface.go` lines 168–170):**
`ListRepoActionSecrets`, `CreateRepoActionSecret`, `DeleteRepoActionSecret` → `commands/actions/actions.go` (`secret-list`, `secret-set`, `secret-delete`).

**Gap math:**
- SDK methods wired into CLI: **3 / 57**
- SDK methods NOT wired: **54** (this includes the 1 repo `UpdateRepoActionSecret` already available upstream but absent from the CLI).
- Capabilities entirely absent from SDK (CLI cannot deliver without a raw-HTTP path): **Run Logs**, plus run lifecycle actions (cancel/rerun/approve), artifact management, org/user/admin run listing, and workflow-file listing (see §4).

---

## 4. CRITICAL — Run Logs finding

**There is NO method to fetch workflow run logs in the forgejo-sdk.**

Verification: `grep -rniE 'func \(c \*Client\).*[Ll]og|/logs|GetRunLog|Logs' forgejo/*.go` (excluding `_test.go`) returned **no output**. A broader sweep for `logs|/logs|GetRunLog|download.*log|log.*download|zip` across all SDK source returned only two unrelated hits in `repo.go` (the `ZipArchive` archive-type enum for repo archive downloads). No method returns `io.ReadCloser`, a log archive, or bytes for action-run logs.

**Implication for "logs lesen":** a CLI `actions runs logs` command **cannot** be built on the SDK as-is. It must use a raw-HTTP path. The underlying Forgejo REST endpoint is (Forgejo **16.0+ only**; absent in 15.0.3 per `forgejo-actions-api-matrix.md`):

```
GET /api/v1/repos/{owner}/{repo}/actions/runs/{run_id}/logs
```

which streams a **zip archive** containing the per-job log files (same shape as GitHub Actions). A CLI implementation will need either (a) a new SDK method added upstream, or (b) the CLI's `forgejoImpl` to perform a raw `do("GET", ...)` with `SetDecodeJSON(nil)` / `io.Copy` to a file, then unzip. There is also a per-job logs variant (`/actions/jobs/{job_id}/logs`) Forgejo exposes (also 16.0+ only); the SDK exposes neither.

---

## 5. Other capabilities the SDK does NOT expose (CLI blockers without raw-HTTP)

1. **Run Logs** — see §4. (top user need; no SDK method)
2. **Run lifecycle** — no `CancelActionRun`, `RerunActionRun`, `ApproveActionRun`. **⚠️ FORGEJO AVAILABILITY (live-verified 2026-08-02):**
   - `POST .../runs/{id}/cancel` → Forgejo 16.0+ only (absent in 15.0.3)
   - `POST .../runs/{id}/rerun` → **Gitea-only** — absent in all Forgejo versions (upstream-blocked)
   - `POST .../runs/{id}/approve` → No API anywhere (UI-only capability)
   
   **See ADR 0010** (rerun parked as upstream-blocked) and **ADR 0011** (live-probe methodology).

   **🟢 UPDATE (2026-08-03):** the SDK is bumped to **v2.4.1-forgejo-16.0.2** and the
   instance is on **Forgejo v16**, so this SDK-gap list is partially resolved — the
   fork now ships `CancelActionRun`, `DeleteActionRun`, `ListActionRunJobs`,
   `GetActionRunLogs`/`GetActionJobLogs`, and the full artifacts surface
   (list/get/download/delete). Cancel/delete/logs/jobs/artifacts are therefore
   CLI-implementable now (plan: `docs/plans/0001-actions-v16-unblock.md`).
   **Still absent in the SDK and in Forgejo:** `RerunActionRun`/`RerunActionRunJob`
   (Gitea-only — #119 stays parked) and `ApproveActionRun` (no API anywhere).
3. **Artifacts** — no list/download/delete for action artifacts, despite `actions_artifacts` test data existing in the SDK repo.
4. **Org / User / Admin run listing** — `ListActionRuns` is **repo-only**; no `ListOrgActionRuns`/`ListUserActionRuns` (though `*RunnerJobs` exist at those scopes).
5. **Org / User / Admin action tasks** — `ListActionTasks` is repo-only.
6. **Workflow file listing** — no method to enumerate a repo's workflow files; only `WorkflowDispatch` (which takes a filename) exists.
7. **Org/User/Admin secrets & variables** exist but the CLI wires none of them.

---

## 6. Registration-token finding

Four parallel methods, one per scope, all returning `(*models.RegistrationToken, *Response, error)`:

| Scope | Method |
|---|---|
| Repo | `GetRepoRunnerRegistrationToken(owner, repo string)` |
| Org | `GetOrgRunnerRegistrationToken(org string)` |
| User | `GetMyRunnerRegistrationToken()` |
| Admin | `GetAdminRunnerRegistrationToken()` |

`RegistrationToken` carries the token string a self-hosted/act-runner uses to register. All four are currently **MISSING** from the CLI. These are cheap, high-value commands (the token is the prerequisite for `Register*Runner` and for bootstrapping any runner outside the API).

---

## 7. Candidate CLI command groups implied

Mirroring the existing `actions` group; sub-groups follow the SDK's scope×capability split. Priorities (★) reflect user value and implementation cost.

**Repo-scoped (under `actions` — extend existing group):**
- `actions secrets list` / `set` / `update` / `delete` ★ (set/list/delete done; add **update**)
- `actions variables list` / `get` / `set` / `update` / `delete` ★
- `actions runs list` ★
- `actions runs view` ★
- `actions runs logs` ★★★ (BLOCKED on SDK — needs raw-HTTP path; top user need)
- `actions tasks list`
- `actions jobs list` / `search`
- `actions runners list` / `view` / `register` / `delete` ★★
- `actions runners registration-token` ★★
- `actions dispatch` ★★ (`workflow_dispatch`)

**Org-scoped (under `org actions …` or new `actions org …`):**
- `org actions secrets …` (list/create/update/delete)
- `org actions variables …` (list/get/create/update/delete)
- `org actions runners …` (list/get/register/delete) + `registration-token`
- `org actions jobs search`

**User-scoped (under `user actions …`):**
- `user actions secrets …`
- `user actions variables …`
- `user actions runners …` + `registration-token`
- `user actions jobs search`

**Admin-scoped (under `admin actions …`):**
- `admin actions runners …` (list/get/register/delete) + `registration-token`
- `admin actions jobs list` / `search`

**Deferred (require raw-HTTP, no SDK backing):**
- `actions runs cancel` / `rerun` / `approve`
- `actions artifacts list` / `download` / `delete`
- `actions workflows list` (enumerate workflow files)

---

*End of audit. File written to `/home/denkhaus/dev/gomodules/forgejo-cli/docs/research/sdk-actions-runner-audit.md`. Not committed.*
