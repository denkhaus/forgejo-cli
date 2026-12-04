// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"io"

	forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
)

// ForgejoService defines the interface for Forgejo API operations.
type ForgejoService interface {
	// Client returns the underlying Forgejo SDK client for direct API access
	Client() *forgejo_sdk.Client

	// Issue operations
	ListIssues(owner, repo string, opts forgejo_sdk.ListIssueOption) ([]*models.Issue, error)
	GetIssue(owner, repo string, index int64) (*models.Issue, error)
	CreateIssue(owner, repo string, opts forgejo_sdk.CreateIssueOption) (*models.Issue, error)
	UpdateIssue(owner, repo string, index int64, opts forgejo_sdk.EditIssueOption) (*models.Issue, error)

	// Issue comments
	ListIssueComments(owner, repo string, index int64, opts forgejo_sdk.ListIssueCommentOptions) ([]*models.Comment, error)
	CreateIssueComment(owner, repo string, index int64, opts forgejo_sdk.CreateIssueCommentOption) (*models.Comment, error)
	DeleteIssueComment(owner, repo string, commentID int64) error

	// Issue labels
	AddIssueLabels(owner, repo string, index int64, opts models.IssueLabelsOption) ([]*models.Label, error)
	ReplaceIssueLabels(owner, repo string, index int64, opts models.IssueLabelsOption) ([]*models.Label, error)
	RemoveIssueLabel(owner, repo string, index int64, labelID int64) error

	// Issue dependencies
	ListIssueDependencies(owner, repo string, index int64, opts forgejo_sdk.ListDependenciesOptions) ([]*models.Issue, error)
	ListIssueBlockedBy(owner, repo string, index int64) ([]*models.Issue, error)
	CreateIssueDependency(owner, repo string, index int64, dependency int64) error
	RemoveIssueDependency(owner, repo string, index int64, dependency int64) error
	ClearIssueDependencies(owner, repo string, index int64) error

	// Smart features
	GetDependencies(owner, repo string, index int64) (*Dependencies, error)
	GetIssueDetailed(owner, repo string, index int64, includeComments, includeDeps bool) (*IssueDetailed, error)

	// Issue assignees and pinning
	GetAssignees(owner, repo string) ([]*models.User, error)
	PinIssue(owner, repo string, index int64) error
	UnpinIssue(owner, repo string, index int64) error

	// Issue conversation locking — the server requires a lock reason (422
	// without) and rejects re-locking a locked issue with 409; both surface
	// as CLI errors (SDK-17.0.2).
	LockIssue(owner, repo string, index int64, reason string) error
	UnlockIssue(owner, repo string, index int64) error

	// Milestone operations
	ListMilestones(owner, repo string, opts forgejo_sdk.ListMilestoneOption) ([]*models.Milestone, error)
	GetMilestone(owner, repo string, id int64) (*models.Milestone, error)
	GetMilestoneByName(owner, repo, name string) (*models.Milestone, error)
	CreateMilestone(owner, repo string, opts forgejo_sdk.CreateMilestoneOption) (*models.Milestone, error)
	UpdateMilestone(owner, repo string, id int64, opts forgejo_sdk.EditMilestoneOption) (*models.Milestone, error)
	DeleteMilestone(owner, repo string, id int64) error

	// Pull request operations
	ListPullRequests(owner, repo string, opts forgejo_sdk.ListPullRequestsOptions) ([]*models.PullRequest, error)
	GetPullRequest(owner, repo string, index int64) (*models.PullRequest, error)
	CreatePullRequest(owner, repo string, opts forgejo_sdk.CreatePullRequestOption) (*models.PullRequest, error)
	UpdatePullRequest(owner, repo string, index int64, opts forgejo_sdk.EditPullRequestOption) (*models.PullRequest, error)
	MergePullRequest(owner, repo string, index int64, opts forgejo_sdk.MergePullRequestOption) (bool, error)
	ListPRCommits(owner, repo string, index int64, opts forgejo_sdk.ListPullRequestCommitsOptions) ([]*models.Commit, error)
	ListPRFiles(owner, repo string, index int64, opts forgejo_sdk.ListPullRequestFilesOptions) ([]*models.ChangedFile, error)
	ListPRReviews(owner, repo string, index int64, opts forgejo_sdk.ListPullReviewsOptions) ([]*models.PullReview, error)

	// PR batching features
	GetPRDetailed(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*PRDetailed, error)
	GetReviewSummary(owner, repo string, index int64) (*ReviewSummary, error)

	// Repository operations
	GetRepo(owner, repo string) (*models.Repository, error)
	ListRepos(opts forgejo_sdk.ListReposOptions) ([]*models.Repository, error)
	SearchRepos(opts forgejo_sdk.SearchRepoOptions) ([]*models.Repository, error)
	CreateRepo(opts forgejo_sdk.CreateRepoOption) (*models.Repository, error)
	DeleteRepo(owner, repo string) error
	ListRepoLabels(owner, repo string, opts forgejo_sdk.ListLabelsOptions) ([]*models.Label, error)
	GetRepoLabel(owner, repo string, id int64) (*models.Label, error)
	CreateRepoLabel(owner, repo string, opts forgejo_sdk.CreateLabelOption) (*models.Label, error)
	UpdateRepoLabel(owner, repo string, id int64, opts forgejo_sdk.EditLabelOption) (*models.Label, error)
	DeleteRepoLabel(owner, repo string, id int64) error

	// Repository collaborators
	ListCollaborators(owner, repo string, opts forgejo_sdk.ListCollaboratorsOptions) ([]*models.User, error)
	AddCollaborator(owner, repo, collaborator string, opts forgejo_sdk.AddCollaboratorOption) error
	DeleteCollaborator(owner, repo, collaborator string) error

	// Repository topics
	ListRepoTopics(owner, repo string, opts forgejo_sdk.ListRepoTopicsOptions) ([]string, error)
	AddRepoTopic(owner, repo, topic string) error
	DeleteRepoTopic(owner, repo, topic string) error
	SetRepoTopics(owner, repo string, list []string) error

	// Releases and assets
	ListReleases(owner, repo string, opts forgejo_sdk.ListReleasesOptions) ([]*models.Release, error)
	GetRelease(owner, repo string, id int64) (*models.Release, error)
	GetReleaseByTag(owner, repo, tag string) (*models.Release, error)
	CreateRelease(owner, repo string, opts forgejo_sdk.CreateReleaseOption) (*models.Release, error)
	UpdateRelease(owner, repo string, id int64, opts forgejo_sdk.EditReleaseOption) (*models.Release, error)
	DeleteRelease(owner, repo string, id int64) error
	ListReleaseAttachments(owner, repo string, release int64, opts forgejo_sdk.ListReleaseAttachmentsOptions) ([]*models.Attachment, error)
	CreateReleaseAttachment(owner, repo string, release int64, file io.Reader, filename string) (*models.Attachment, error)
	DeleteReleaseAttachment(owner, repo string, release, id int64) error

	// Branch operations
	ListBranches(owner, repo string, opts forgejo_sdk.ListRepoBranchesOptions) ([]*models.Branch, error)
	CreateBranch(owner, repo string, opts forgejo_sdk.CreateBranchOption) (*models.Branch, error)
	DeleteBranch(owner, repo string, branch string) error
	ListBranchProtections(owner, repo string, opts forgejo_sdk.ListBranchProtectionsOptions) ([]*models.BranchProtection, error)
	CreateBranchProtection(owner, repo string, opt models.CreateBranchProtectionOption) (*models.BranchProtection, error)
	DeleteBranchProtection(owner, repo string, name string) error

	// User info
	GetMyUserInfo() (*models.User, error)

	// Organizations
	ListOrgs(opts forgejo_sdk.ListOrgsOptions) ([]*models.Organization, error)
	GetOrg(orgname string) (*models.Organization, error)
	CreateOrg(opts forgejo_sdk.CreateOrgOption) (*models.Organization, error)
	DeleteOrg(orgname string) error
	RenameOrg(orgname string, opts models.RenameOrgOption) error
	ListOrgRepos(org string, opts forgejo_sdk.ListOrgReposOptions) ([]*models.Repository, error)
	ListOrgTeams(org string, opts forgejo_sdk.ListTeamsOptions) ([]*models.Team, error)
	ListOrgMembers(org string, opts forgejo_sdk.ListOrgMembershipOption) ([]*models.User, error)
	ListTeamMembers(teamID int64, opts forgejo_sdk.ListTeamMembersOptions) ([]*models.User, error)
	AddTeamRepo(teamID int64, org, repo string) error

	// Wiki
	ListWikiPages(owner, repo string, opts forgejo_sdk.ListWikiPagesOption) ([]*models.WikiPageMetaData, error)
	GetWikiPage(owner, repo, pageName string) (*models.WikiPage, error)
	CreateWikiPage(owner, repo string, opts models.CreateWikiPageOptions) (*models.WikiPage, error)
	UpdateWikiPage(owner, repo, pageName string, opts models.CreateWikiPageOptions) (*models.WikiPage, error)
	DeleteWikiPage(owner, repo, pageName string) error

	// Repository extras (mirror sync, git notes)
	MirrorSync(owner, repo string) error
	SetNote(owner, repo, sha string, opts models.NoteOptions) (*models.Note, error)
	GetNote(owner, repo, sha string) (*models.Note, error)

	// PR reviews
	CreatePullReview(owner, repo string, index int64, opts forgejo_sdk.CreatePullReviewOptions) (*models.PullReview, error)
	SubmitPullReview(owner, repo string, index, id int64, opts forgejo_sdk.SubmitPullReviewOptions) (*models.PullReview, error)
	DismissPullReview(owner, repo string, index, id int64, opts models.DismissPullReviewOptions) error
	UnDismissPullReview(owner, repo string, index, id int64) error
	CreateReviewRequests(owner, repo string, index int64, opts models.PullReviewRequestOptions) error
	DeleteReviewRequests(owner, repo string, index int64, opts models.PullReviewRequestOptions) error

	// User (heatmap, follow)
	GetUserHeatmap(username string) ([]*models.UserHeatmapData, error)
	FollowUser(target string) error
	UnfollowUser(target string) error
	ListMyFollowing(opts forgejo_sdk.ListFollowingOptions) ([]*models.User, error)

	// Blocks (user and org)
	BlockUser(username string) error
	UnblockUser(username string) error
	ListBlockedUsers(opts forgejo_sdk.ListBlockedUsersOption) ([]*models.BlockedUser, error)
	BlockOrgUser(org, username string) error
	UnblockOrgUser(org, username string) error
	ListOrgBlockedUsers(org string, opts forgejo_sdk.ListBlockedUsersOption) ([]*models.BlockedUser, error)

	// Admin (cron)
	ListCronTasks(opts forgejo_sdk.ListCronTaskOptions) ([]*models.Cron, error)
	RunCronTask(task string) error

	// Actions (repo secrets)
	ListRepoActionSecrets(owner, repo string, opts forgejo_sdk.ListRepoActionSecretOption) ([]*models.Secret, error)
	CreateRepoActionSecret(owner, repo string, opts forgejo_sdk.CreateSecretOption) error
	UpdateRepoActionSecret(owner, repo, name string, opts forgejo_sdk.UpdateRepoActionSecretOption) error
	DeleteRepoActionSecret(owner, repo, name string) error

	// Actions (repo variables)
	ListRepoActionVariables(owner, repo string, opts forgejo_sdk.ListRepoActionVariablesOption) ([]*models.ActionVariable, error)
	GetRepoActionVariable(owner, repo, name string) (*models.ActionVariable, error)
	CreateRepoActionVariable(owner, repo, name string, opts models.CreateVariableOption) error
	UpdateRepoActionVariable(owner, repo, name string, opts models.UpdateVariableOption) error
	DeleteRepoActionVariable(owner, repo, name string) error

	// Actions (runs)
	ListActionRuns(owner, repo string, opts forgejo_sdk.ListActionRunsOption) ([]*models.ActionRun, error)
	GetActionRun(owner, repo string, runID int64) (*models.ActionRun, error)
	// CancelActionRun and DeleteActionRun operate by the run's internal DB id —
	// resolve a displayed run-number first via ResolveRunID (#76, plan 0001 W1).
	CancelActionRun(owner, repo string, runID int64) error
	DeleteActionRun(owner, repo string, runID int64) error
	// ListActionRunJobs lists a run's jobs (plan 0001 W2). The job ID + attempt
	// are what runs logs --job (W3) needs. The v16 route carries no pagination/
	// filter params (SDK-bound), so large runs return all jobs in one page.
	ListActionRunJobs(owner, repo string, runID int64) ([]*models.ActionRunJob, error)

	// GetActionRunJob fetches a single job by its internal id (repo-scoped
	// SDK-17.0.2 route), including the job's step list.
	GetActionRunJob(owner, repo string, jobID int64) (*models.ActionRunJob, error)
	// RerunActionRun re-runs a completed workflow run (by internal id);
	// rerunning a pending/running run fails server-side with 400.
	RerunActionRun(owner, repo string, runID int64) error
	// RerunActionJob re-runs a completed job together with its dependents
	// (by internal id); rerunning a pending/running job fails with 400.
	RerunActionJob(owner, repo string, jobID int64) error

	// GetActionRunLogs streams a ZIP of per-job logs for a workflow run (plan
	// 0001 W3). The caller must close the returned reader.
	GetActionRunLogs(owner, repo string, runID int64) (io.ReadCloser, error)
	// GetActionJobLogs streams the plain-text log of a single job; the jobID +
	// attempt come from `runs jobs`. attempt==0 selects the latest attempt.
	GetActionJobLogs(owner, repo string, jobID, attempt int64) (io.ReadCloser, error)

	// Actions (artifacts) — plan 0001 W4. Artifacts are keyed by their own
	// artifactID, so get/download/delete take it directly. ListActionRunArtifacts
	// is run-scoped and takes the run's internal DB id (resolve a run-number via
	// ResolveRunID first). DownloadActionArtifact streams the artifact ZIP; the
	// caller must close the returned reader.
	ListActionArtifacts(owner, repo string, opts forgejo_sdk.ListActionArtifactsOption) ([]*models.ActionArtifact, error)
	ListActionRunArtifacts(owner, repo string, runID int64, opts forgejo_sdk.ListActionArtifactsOption) ([]*models.ActionArtifact, error)
	GetActionArtifact(owner, repo string, artifactID int64) (*models.ActionArtifact, error)
	DownloadActionArtifact(owner, repo string, artifactID int64) (io.ReadCloser, error)
	DeleteActionArtifact(owner, repo string, artifactID int64) error

	// Actions (tasks) — runner-internal execution units; surface per #55
	ListActionTasks(owner, repo string, opts forgejo_sdk.ListActionTasksOption) ([]*models.ActionTask, error)

	// Actions (dispatch)
	DispatchWorkflow(owner, repo, workflowFilename string, opts forgejo_sdk.WorkflowDispatchOption) (*models.ActionRun, error)

	// Actions (runners) — repo scope; surface per decision #46
	ListRepoRunners(owner, repo string, opts forgejo_sdk.ListActionRunnersOption) ([]*models.ActionRunner, error)
	GetRepoRunner(owner, repo string, runnerID int64) (*models.ActionRunner, error)
	DeleteRepoRunner(owner, repo string, runnerID int64) error
	GetRepoRunnerRegistrationToken(owner, repo string) (*models.RegistrationToken, error)

	// Actions (org scope) — surface per decision #45 (Option A)
	ListOrgActionSecrets(org string, opts forgejo_sdk.ListOrgActionSecretOption) ([]*models.Secret, error)
	CreateOrgActionSecret(org string, opts forgejo_sdk.CreateSecretOption) error
	DeleteOrgActionSecret(org, name string) error
	ListOrgActionVariables(org string, opts forgejo_sdk.ListOrgActionVariablesOption) ([]*models.ActionVariable, error)
	GetOrgActionVariable(org, name string) (*models.ActionVariable, error)
	CreateOrgActionVariable(org, name string, opts models.CreateVariableOption) error
	DeleteOrgActionVariable(org, name string) error
	ListOrgRunners(org string, opts forgejo_sdk.ListActionRunnersOption) ([]*models.ActionRunner, error)
	GetOrgRunner(org string, runnerID int64) (*models.ActionRunner, error)
	DeleteOrgRunner(org string, runnerID int64) error
	GetOrgRunnerRegistrationToken(org string) (*models.RegistrationToken, error)
	SearchOrgRunnerJobs(org string, opts forgejo_sdk.SearchOrgRunnerJobsOption) ([]*models.ActionRunJob, error)

	// Actions (user scope) — surface per decision #45 (Option A); authenticated user
	ListUserActionSecrets(opts forgejo_sdk.ListUserActionSecretOption) ([]*models.Secret, error)
	CreateUserActionSecret(opts forgejo_sdk.CreateSecretOption) error
	DeleteUserActionSecret(name string) error
	ListUserActionVariables(opts forgejo_sdk.ListUserActionVariablesOption) ([]*models.ActionVariable, error)
	GetUserActionVariable(name string) (*models.ActionVariable, error)
	CreateUserActionVariable(name string, opts models.CreateVariableOption) error
	DeleteUserActionVariable(name string) error
	ListUserRunners(opts forgejo_sdk.ListActionRunnersOption) ([]*models.ActionRunner, error)
	GetUserRunner(runnerID int64) (*models.ActionRunner, error)
	DeleteUserRunner(runnerID int64) error
	GetMyRunnerRegistrationToken() (*models.RegistrationToken, error)
	SearchUserRunnerJobs(opts forgejo_sdk.SearchUserRunnerJobsOption) ([]*models.ActionRunJob, error)
}
