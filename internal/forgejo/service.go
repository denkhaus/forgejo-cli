// Package forgejo provides the Forgejo API client wrapper for the CLI.
package forgejo

import (
	"io"

	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
	"github.com/samber/do/v2"
)

// forgejoImpl is the private implementation of ForgejoService.
type forgejoImpl struct {
	client *forgejo_sdk.Client
}

// Ensure forgejoImpl implements ForgejoService at compile time
var _ shared.ForgejoService = (*forgejoImpl)(nil)

// ProvideService creates and returns a ForgejoService instance.
func ProvideService(injector do.Injector) (shared.ForgejoService, error) {
	cfg := do.MustInvoke[config.ConfigService](injector)

	client, err := forgejo_sdk.NewClient(
		cfg.GetForgejoURL(),
		forgejo_sdk.SetToken(cfg.GetForgejoToken()),
	)
	if err != nil {
		return nil, err
	}

	return &forgejoImpl{client: client}, nil
}

// Client returns the underlying Forgejo SDK client.
func (p *forgejoImpl) Client() *forgejo_sdk.Client {
	return p.client
}

// Issue operations

func (p *forgejoImpl) ListIssues(owner, repo string, opts forgejo_sdk.ListIssueOption) ([]*models.Issue, error) {
	issues, _, err := p.client.ListRepoIssues(owner, repo, opts)
	return issues, err
}

func (p *forgejoImpl) GetIssue(owner, repo string, index int64) (*models.Issue, error) {
	issue, _, err := p.client.GetIssue(owner, repo, index)
	return issue, err
}

func (p *forgejoImpl) CreateIssue(owner, repo string, opts forgejo_sdk.CreateIssueOption) (*models.Issue, error) {
	issue, _, err := p.client.CreateIssue(owner, repo, opts)
	return issue, err
}

func (p *forgejoImpl) UpdateIssue(owner, repo string, index int64, opts forgejo_sdk.EditIssueOption) (*models.Issue, error) {
	issue, _, err := p.client.EditIssue(owner, repo, index, opts)
	return issue, err
}

// Issue comments

func (p *forgejoImpl) ListIssueComments(owner, repo string, index int64, opts forgejo_sdk.ListIssueCommentOptions) ([]*models.Comment, error) {
	comments, _, err := p.client.ListIssueComments(owner, repo, index, opts)
	return comments, err
}

func (p *forgejoImpl) CreateIssueComment(owner, repo string, index int64, opts forgejo_sdk.CreateIssueCommentOption) (*models.Comment, error) {
	comment, _, err := p.client.CreateIssueComment(owner, repo, index, opts)
	return comment, err
}

func (p *forgejoImpl) DeleteIssueComment(owner, repo string, commentID int64) error {
	_, err := p.client.DeleteIssueComment(owner, repo, commentID)
	return err
}

// Issue labels

func (p *forgejoImpl) AddIssueLabels(owner, repo string, index int64, opts models.IssueLabelsOption) ([]*models.Label, error) {
	labels, _, err := p.client.AddIssueLabels(owner, repo, index, opts)
	return labels, err
}

func (p *forgejoImpl) ReplaceIssueLabels(owner, repo string, index int64, opts models.IssueLabelsOption) ([]*models.Label, error) {
	labels, _, err := p.client.ReplaceIssueLabels(owner, repo, index, opts)
	return labels, err
}

func (p *forgejoImpl) RemoveIssueLabel(owner, repo string, index int64, labelID int64) error {
	_, err := p.client.DeleteIssueLabel(owner, repo, index, labelID)
	return err
}

// Issue dependencies

func (p *forgejoImpl) ListIssueDependencies(owner, repo string, index int64, opts forgejo_sdk.ListDependenciesOptions) ([]*models.Issue, error) {
	issues, _, err := p.client.ListIssueDependencies(owner, repo, index, opts)
	return issues, err
}

func (p *forgejoImpl) ListIssueBlockedBy(owner, repo string, index int64) ([]*models.Issue, error) {
	issues, _, err := p.client.ListBlockedIssues(owner, repo, index)
	return issues, err
}

func (p *forgejoImpl) CreateIssueDependency(owner, repo string, index int64, dependency int64) error {
	_, err := p.client.CreateIssueDependency(owner, repo, index, forgejo_sdk.CreateIssueDependencyOption{
		NewDependency: dependency,
	})
	return err
}

func (p *forgejoImpl) RemoveIssueDependency(owner, repo string, index int64, dependency int64) error {
	_, err := p.client.RemoveIssueDependency(owner, repo, index, dependency)
	return err
}

// Pull request operations

func (p *forgejoImpl) ListPullRequests(owner, repo string, opts forgejo_sdk.ListPullRequestsOptions) ([]*models.PullRequest, error) {
	prs, _, err := p.client.ListRepoPullRequests(owner, repo, opts)
	return prs, err
}

func (p *forgejoImpl) GetPullRequest(owner, repo string, index int64) (*models.PullRequest, error) {
	pr, _, err := p.client.GetPullRequest(owner, repo, index)
	return pr, err
}

func (p *forgejoImpl) CreatePullRequest(owner, repo string, opts forgejo_sdk.CreatePullRequestOption) (*models.PullRequest, error) {
	pr, _, err := p.client.CreatePullRequest(owner, repo, opts)
	return pr, err
}

func (p *forgejoImpl) UpdatePullRequest(owner, repo string, index int64, opts forgejo_sdk.EditPullRequestOption) (*models.PullRequest, error) {
	pr, _, err := p.client.EditPullRequest(owner, repo, index, opts)
	return pr, err
}

func (p *forgejoImpl) MergePullRequest(owner, repo string, index int64, opts forgejo_sdk.MergePullRequestOption) (bool, error) {
	merged, _, err := p.client.MergePullRequest(owner, repo, index, opts)
	return merged, err
}

func (p *forgejoImpl) ListPRCommits(owner, repo string, index int64, opts forgejo_sdk.ListPullRequestCommitsOptions) ([]*models.Commit, error) {
	commits, _, err := p.client.ListPullRequestCommits(owner, repo, index, opts)
	return commits, err
}

func (p *forgejoImpl) ListPRFiles(owner, repo string, index int64, opts forgejo_sdk.ListPullRequestFilesOptions) ([]*models.ChangedFile, error) {
	files, _, err := p.client.ListPullRequestFiles(owner, repo, index, opts)
	return files, err
}

// Repository operations

func (p *forgejoImpl) GetRepo(owner, repo string) (*models.Repository, error) {
	repository, _, err := p.client.GetRepo(owner, repo)
	return repository, err
}

func (p *forgejoImpl) ListRepos(opts forgejo_sdk.ListReposOptions) ([]*models.Repository, error) {
	repos, _, err := p.client.ListMyRepos(opts)
	return repos, err
}

func (p *forgejoImpl) SearchRepos(opts forgejo_sdk.SearchRepoOptions) ([]*models.Repository, error) {
	repos, _, err := p.client.SearchRepos(opts)
	return repos, err
}

func (p *forgejoImpl) CreateRepo(opts forgejo_sdk.CreateRepoOption) (*models.Repository, error) {
	repo, _, err := p.client.CreateRepo(opts)
	return repo, err
}

func (p *forgejoImpl) DeleteRepo(owner, repo string) error {
	_, err := p.client.DeleteRepo(owner, repo)
	return err
}

func (p *forgejoImpl) ListRepoLabels(owner, repo string, opts forgejo_sdk.ListLabelsOptions) ([]*models.Label, error) {
	labels, _, err := p.client.ListRepoLabels(owner, repo, opts)
	return labels, err
}

func (p *forgejoImpl) GetRepoLabel(owner, repo string, id int64) (*models.Label, error) {
	label, _, err := p.client.GetRepoLabel(owner, repo, id)
	return label, err
}

func (p *forgejoImpl) CreateRepoLabel(owner, repo string, opts forgejo_sdk.CreateLabelOption) (*models.Label, error) {
	label, _, err := p.client.CreateLabel(owner, repo, opts)
	return label, err
}

func (p *forgejoImpl) UpdateRepoLabel(owner, repo string, id int64, opts forgejo_sdk.EditLabelOption) (*models.Label, error) {
	label, _, err := p.client.EditLabel(owner, repo, id, opts)
	return label, err
}

func (p *forgejoImpl) DeleteRepoLabel(owner, repo string, id int64) error {
	_, err := p.client.DeleteLabel(owner, repo, id)
	return err
}

// Repository collaborators

func (p *forgejoImpl) ListCollaborators(owner, repo string, opts forgejo_sdk.ListCollaboratorsOptions) ([]*models.User, error) {
	users, _, err := p.client.ListCollaborators(owner, repo, opts)
	return users, err
}

func (p *forgejoImpl) AddCollaborator(owner, repo, collaborator string, opts forgejo_sdk.AddCollaboratorOption) error {
	_, err := p.client.AddCollaborator(owner, repo, collaborator, opts)
	return err
}

func (p *forgejoImpl) DeleteCollaborator(owner, repo, collaborator string) error {
	_, err := p.client.DeleteCollaborator(owner, repo, collaborator)
	return err
}

// Repository topics

func (p *forgejoImpl) ListRepoTopics(owner, repo string, opts forgejo_sdk.ListRepoTopicsOptions) ([]string, error) {
	topics, _, err := p.client.ListRepoTopics(owner, repo, opts)
	return topics, err
}

func (p *forgejoImpl) AddRepoTopic(owner, repo, topic string) error {
	_, err := p.client.AddRepoTopic(owner, repo, topic)
	return err
}

func (p *forgejoImpl) DeleteRepoTopic(owner, repo, topic string) error {
	_, err := p.client.DeleteRepoTopic(owner, repo, topic)
	return err
}

func (p *forgejoImpl) SetRepoTopics(owner, repo string, list []string) error {
	_, err := p.client.SetRepoTopics(owner, repo, list)
	return err
}

// Releases and assets

func (p *forgejoImpl) ListReleases(owner, repo string, opts forgejo_sdk.ListReleasesOptions) ([]*models.Release, error) {
	rs, _, err := p.client.ListReleases(owner, repo, opts)
	return rs, err
}

func (p *forgejoImpl) GetReleaseByTag(owner, repo, tag string) (*models.Release, error) {
	r, _, err := p.client.GetReleaseByTag(owner, repo, tag)
	return r, err
}

func (p *forgejoImpl) GetRelease(owner, repo string, id int64) (*models.Release, error) {
	r, _, err := p.client.GetRelease(owner, repo, id)
	return r, err
}

func (p *forgejoImpl) CreateRelease(owner, repo string, opts forgejo_sdk.CreateReleaseOption) (*models.Release, error) {
	r, _, err := p.client.CreateRelease(owner, repo, opts)
	return r, err
}

func (p *forgejoImpl) UpdateRelease(owner, repo string, id int64, opts forgejo_sdk.EditReleaseOption) (*models.Release, error) {
	r, _, err := p.client.EditRelease(owner, repo, id, opts)
	return r, err
}

func (p *forgejoImpl) DeleteRelease(owner, repo string, id int64) error {
	_, err := p.client.DeleteRelease(owner, repo, id)
	return err
}

func (p *forgejoImpl) ListReleaseAttachments(owner, repo string, release int64, opts forgejo_sdk.ListReleaseAttachmentsOptions) ([]*models.Attachment, error) {
	as, _, err := p.client.ListReleaseAttachments(owner, repo, release, opts)
	return as, err
}

func (p *forgejoImpl) CreateReleaseAttachment(owner, repo string, release int64, file io.Reader, filename string) (*models.Attachment, error) {
	a, _, err := p.client.CreateReleaseAttachment(owner, repo, release, file, filename)
	return a, err
}

func (p *forgejoImpl) DeleteReleaseAttachment(owner, repo string, release, id int64) error {
	_, err := p.client.DeleteReleaseAttachment(owner, repo, release, id)
	return err
}

// Branch operations

func (p *forgejoImpl) ListBranches(owner, repo string, opts forgejo_sdk.ListRepoBranchesOptions) ([]*models.Branch, error) {
	branches, _, err := p.client.ListRepoBranches(owner, repo, opts)
	return branches, err
}

func (p *forgejoImpl) CreateBranch(owner, repo string, opts forgejo_sdk.CreateBranchOption) (*models.Branch, error) {
	branch, _, err := p.client.CreateBranch(owner, repo, opts)
	return branch, err
}

func (p *forgejoImpl) DeleteBranch(owner, repo string, branch string) error {
	_, _, err := p.client.DeleteRepoBranch(owner, repo, branch)
	return err
}

func (p *forgejoImpl) ListBranchProtections(owner, repo string, opts forgejo_sdk.ListBranchProtectionsOptions) ([]*models.BranchProtection, error) {
	bps, _, err := p.client.ListBranchProtections(owner, repo, opts)
	return bps, err
}

func (p *forgejoImpl) CreateBranchProtection(owner, repo string, opt models.CreateBranchProtectionOption) (*models.BranchProtection, error) {
	bp, _, err := p.client.CreateBranchProtection(owner, repo, opt)
	return bp, err
}

func (p *forgejoImpl) DeleteBranchProtection(owner, repo string, name string) error {
	_, err := p.client.DeleteBranchProtection(owner, repo, name)
	return err
}

// Issue assignees and pinning

func (p *forgejoImpl) GetAssignees(owner, repo string) ([]*models.User, error) {
	users, _, err := p.client.GetAssignees(owner, repo)
	return users, err
}

func (p *forgejoImpl) PinIssue(owner, repo string, index int64) error {
	_, err := p.client.PinIssue(owner, repo, index)
	return err
}

func (p *forgejoImpl) UnpinIssue(owner, repo string, index int64) error {
	_, err := p.client.UnpinIssue(owner, repo, index)
	return err
}

func (p *forgejoImpl) LockIssue(owner, repo string, index int64, reason string) error {
	_, err := p.client.LockIssue(owner, repo, index, models.IssueLockOption{Reason: reason})
	return err
}

func (p *forgejoImpl) UnlockIssue(owner, repo string, index int64) error {
	_, err := p.client.UnlockIssue(owner, repo, index)
	return err
}

// Milestone operations

func (p *forgejoImpl) ListMilestones(owner, repo string, opts forgejo_sdk.ListMilestoneOption) ([]*models.Milestone, error) {
	ms, _, err := p.client.ListRepoMilestones(owner, repo, opts)
	return ms, err
}

func (p *forgejoImpl) GetMilestone(owner, repo string, id int64) (*models.Milestone, error) {
	m, _, err := p.client.GetMilestone(owner, repo, id)
	return m, err
}

func (p *forgejoImpl) GetMilestoneByName(owner, repo, name string) (*models.Milestone, error) {
	m, _, err := p.client.GetMilestoneByName(owner, repo, name)
	return m, err
}

func (p *forgejoImpl) CreateMilestone(owner, repo string, opts forgejo_sdk.CreateMilestoneOption) (*models.Milestone, error) {
	m, _, err := p.client.CreateMilestone(owner, repo, opts)
	return m, err
}

func (p *forgejoImpl) UpdateMilestone(owner, repo string, id int64, opts forgejo_sdk.EditMilestoneOption) (*models.Milestone, error) {
	m, _, err := p.client.EditMilestone(owner, repo, id, opts)
	return m, err
}

func (p *forgejoImpl) DeleteMilestone(owner, repo string, id int64) error {
	_, err := p.client.DeleteMilestone(owner, repo, id)
	return err
}

// User info

func (p *forgejoImpl) GetMyUserInfo() (*models.User, error) {
	user, _, err := p.client.GetMyUserInfo()
	return user, err
}

// Organizations

func (p *forgejoImpl) ListOrgs(opts forgejo_sdk.ListOrgsOptions) ([]*models.Organization, error) {
	orgs, _, err := p.client.ListMyOrgs(opts)
	return orgs, err
}

func (p *forgejoImpl) GetOrg(orgname string) (*models.Organization, error) {
	org, _, err := p.client.GetOrg(orgname)
	return org, err
}

func (p *forgejoImpl) CreateOrg(opts forgejo_sdk.CreateOrgOption) (*models.Organization, error) {
	org, _, err := p.client.CreateOrg(opts)
	return org, err
}

func (p *forgejoImpl) DeleteOrg(orgname string) error {
	_, err := p.client.DeleteOrg(orgname)
	return err
}

func (p *forgejoImpl) RenameOrg(orgname string, opts models.RenameOrgOption) error {
	_, err := p.client.RenameOrg(orgname, opts)
	return err
}

func (p *forgejoImpl) ListOrgRepos(org string, opts forgejo_sdk.ListOrgReposOptions) ([]*models.Repository, error) {
	repos, _, err := p.client.ListOrgRepos(org, opts)
	return repos, err
}

func (p *forgejoImpl) ListOrgTeams(org string, opts forgejo_sdk.ListTeamsOptions) ([]*models.Team, error) {
	teams, _, err := p.client.ListOrgTeams(org, opts)
	return teams, err
}

func (p *forgejoImpl) ListOrgMembers(org string, opts forgejo_sdk.ListOrgMembershipOption) ([]*models.User, error) {
	members, _, err := p.client.ListOrgMembership(org, opts)
	return members, err
}

func (p *forgejoImpl) ListTeamMembers(teamID int64, opts forgejo_sdk.ListTeamMembersOptions) ([]*models.User, error) {
	members, _, err := p.client.ListTeamMembers(teamID, opts)
	return members, err
}

func (p *forgejoImpl) AddTeamRepo(teamID int64, org, repo string) error {
	_, err := p.client.AddTeamRepository(teamID, org, repo)
	return err
}

// Wiki

func (p *forgejoImpl) ListWikiPages(owner, repo string, opts forgejo_sdk.ListWikiPagesOption) ([]*models.WikiPageMetaData, error) {
	pages, _, err := p.client.ListRepoWikiPages(owner, repo, opts)
	return pages, err
}

func (p *forgejoImpl) GetWikiPage(owner, repo, pageName string) (*models.WikiPage, error) {
	page, _, err := p.client.GetRepoWikiPage(owner, repo, pageName)
	return page, err
}

func (p *forgejoImpl) CreateWikiPage(owner, repo string, opts models.CreateWikiPageOptions) (*models.WikiPage, error) {
	page, _, err := p.client.CreateRepoWikiPage(owner, repo, opts)
	return page, err
}

func (p *forgejoImpl) UpdateWikiPage(owner, repo, pageName string, opts models.CreateWikiPageOptions) (*models.WikiPage, error) {
	page, _, err := p.client.EditRepoWikiPage(owner, repo, pageName, opts)
	return page, err
}

func (p *forgejoImpl) DeleteWikiPage(owner, repo, pageName string) error {
	_, err := p.client.DeleteRepoWikiPage(owner, repo, pageName)
	return err
}

// Repository extras (mirror sync, git notes)

func (p *forgejoImpl) MirrorSync(owner, repo string) error {
	_, err := p.client.MirrorSync(owner, repo)
	return err
}

func (p *forgejoImpl) SetNote(owner, repo, sha string, opts models.NoteOptions) (*models.Note, error) {
	note, _, err := p.client.SetNote(owner, repo, sha, opts)
	return note, err
}

func (p *forgejoImpl) GetNote(owner, repo, sha string) (*models.Note, error) {
	note, _, err := p.client.GetNote(owner, repo, sha)
	return note, err
}

// PR reviews

func (p *forgejoImpl) CreatePullReview(owner, repo string, index int64, opts forgejo_sdk.CreatePullReviewOptions) (*models.PullReview, error) {
	r, _, err := p.client.CreatePullReview(owner, repo, index, opts)
	return r, err
}

func (p *forgejoImpl) SubmitPullReview(owner, repo string, index, id int64, opts forgejo_sdk.SubmitPullReviewOptions) (*models.PullReview, error) {
	r, _, err := p.client.SubmitPullReview(owner, repo, index, id, opts)
	return r, err
}

func (p *forgejoImpl) DismissPullReview(owner, repo string, index, id int64, opts models.DismissPullReviewOptions) error {
	_, err := p.client.DismissPullReview(owner, repo, index, id, opts)
	return err
}

func (p *forgejoImpl) UnDismissPullReview(owner, repo string, index, id int64) error {
	_, err := p.client.UnDismissPullReview(owner, repo, index, id)
	return err
}

func (p *forgejoImpl) CreateReviewRequests(owner, repo string, index int64, opts models.PullReviewRequestOptions) error {
	_, err := p.client.CreateReviewRequests(owner, repo, index, opts)
	return err
}

func (p *forgejoImpl) DeleteReviewRequests(owner, repo string, index int64, opts models.PullReviewRequestOptions) error {
	_, err := p.client.DeleteReviewRequests(owner, repo, index, opts)
	return err
}

// User (heatmap, follow)

func (p *forgejoImpl) GetUserHeatmap(username string) ([]*models.UserHeatmapData, error) {
	data, _, err := p.client.GetUserHeatmapData(username)
	return data, err
}

func (p *forgejoImpl) FollowUser(target string) error {
	_, err := p.client.Follow(target)
	return err
}

func (p *forgejoImpl) UnfollowUser(target string) error {
	_, err := p.client.Unfollow(target)
	return err
}

func (p *forgejoImpl) ListMyFollowing(opts forgejo_sdk.ListFollowingOptions) ([]*models.User, error) {
	users, _, err := p.client.ListMyFollowing(opts)
	return users, err
}

// Blocks (user and org)

func (p *forgejoImpl) BlockUser(username string) error {
	_, err := p.client.BlockUser(username)
	return err
}

func (p *forgejoImpl) UnblockUser(username string) error {
	_, err := p.client.UnblockUser(username)
	return err
}

func (p *forgejoImpl) ListBlockedUsers(opts forgejo_sdk.ListBlockedUsersOption) ([]*models.BlockedUser, error) {
	users, _, err := p.client.ListBlockedUsers(opts)
	return users, err
}

func (p *forgejoImpl) BlockOrgUser(org, username string) error {
	_, err := p.client.BlockOrgUser(org, username)
	return err
}

func (p *forgejoImpl) UnblockOrgUser(org, username string) error {
	_, err := p.client.UnblockOrgUser(org, username)
	return err
}

func (p *forgejoImpl) ListOrgBlockedUsers(org string, opts forgejo_sdk.ListBlockedUsersOption) ([]*models.BlockedUser, error) {
	users, _, err := p.client.ListOrgBlockedUsers(org, opts)
	return users, err
}

// Admin (cron)

func (p *forgejoImpl) ListCronTasks(opts forgejo_sdk.ListCronTaskOptions) ([]*models.Cron, error) {
	tasks, _, err := p.client.ListCronTasks(opts)
	return tasks, err
}

func (p *forgejoImpl) RunCronTask(task string) error {
	_, err := p.client.RunCronTasks(task)
	return err
}

// Actions (repo secrets)

func (p *forgejoImpl) ListRepoActionSecrets(owner, repo string, opts forgejo_sdk.ListRepoActionSecretOption) ([]*models.Secret, error) {
	secrets, _, err := p.client.ListRepoActionSecret(owner, repo, opts)
	return secrets, err
}

func (p *forgejoImpl) CreateRepoActionSecret(owner, repo string, opts forgejo_sdk.CreateSecretOption) error {
	_, err := p.client.CreateRepoActionSecret(owner, repo, opts)
	return err
}

func (p *forgejoImpl) DeleteRepoActionSecret(owner, repo, name string) error {
	_, err := p.client.DeleteRepoActionSecret(owner, repo, name)
	return err
}

func (p *forgejoImpl) UpdateRepoActionSecret(owner, repo, name string, opts forgejo_sdk.UpdateRepoActionSecretOption) error {
	_, err := p.client.UpdateRepoActionSecret(owner, repo, name, opts)
	return err
}

// Actions (repo variables)

func (p *forgejoImpl) ListRepoActionVariables(owner, repo string, opts forgejo_sdk.ListRepoActionVariablesOption) ([]*models.ActionVariable, error) {
	variables, _, err := p.client.ListRepoActionVariables(owner, repo, opts)
	return variables, err
}

func (p *forgejoImpl) GetRepoActionVariable(owner, repo, name string) (*models.ActionVariable, error) {
	variable, _, err := p.client.GetRepoActionVariable(owner, repo, name)
	return variable, err
}

func (p *forgejoImpl) CreateRepoActionVariable(owner, repo, name string, opts models.CreateVariableOption) error {
	_, err := p.client.CreateRepoActionVariable(owner, repo, name, opts)
	return err
}

func (p *forgejoImpl) UpdateRepoActionVariable(owner, repo, name string, opts models.UpdateVariableOption) error {
	_, err := p.client.UpdateRepoActionVariable(owner, repo, name, opts)
	return err
}

func (p *forgejoImpl) DeleteRepoActionVariable(owner, repo, name string) error {
	_, err := p.client.DeleteRepoActionVariable(owner, repo, name)
	return err
}

// Actions (runs)

func (p *forgejoImpl) ListActionRuns(owner, repo string, opts forgejo_sdk.ListActionRunsOption) ([]*models.ActionRun, error) {
	runs, _, err := p.client.ListActionRuns(owner, repo, opts)
	return runs, err
}

func (p *forgejoImpl) GetActionRun(owner, repo string, runID int64) (*models.ActionRun, error) {
	run, _, err := p.client.GetActionRun(owner, repo, runID)
	return run, err
}

func (p *forgejoImpl) CancelActionRun(owner, repo string, runID int64) error {
	_, err := p.client.CancelActionRun(owner, repo, runID)
	return err
}

func (p *forgejoImpl) DeleteActionRun(owner, repo string, runID int64) error {
	_, err := p.client.DeleteActionRun(owner, repo, runID)
	return err
}

func (p *forgejoImpl) ListActionRunJobs(owner, repo string, runID int64) ([]*models.ActionRunJob, error) {
	jobs, _, err := p.client.ListActionRunJobs(owner, repo, runID)
	return jobs, err
}

func (p *forgejoImpl) GetActionRunJob(owner, repo string, jobID int64) (*models.ActionRunJob, error) {
	job, _, err := p.client.GetActionRunJob(owner, repo, jobID)
	return job, err
}

func (p *forgejoImpl) RerunActionRun(owner, repo string, runID int64) error {
	_, err := p.client.RerunActionRun(owner, repo, runID)
	return err
}

func (p *forgejoImpl) RerunActionJob(owner, repo string, jobID int64) error {
	_, err := p.client.RerunActionJob(owner, repo, jobID)
	return err
}

func (p *forgejoImpl) GetActionRunLogs(owner, repo string, runID int64) (io.ReadCloser, error) {
	r, _, err := p.client.GetActionRunLogs(owner, repo, runID)
	return r, err
}

func (p *forgejoImpl) GetActionJobLogs(owner, repo string, jobID, attempt int64) (io.ReadCloser, error) {
	r, _, err := p.client.GetActionJobLogs(owner, repo, jobID, forgejo_sdk.GetActionJobLogsOption{Attempt: attempt})
	return r, err
}

// Actions (artifacts)

func (p *forgejoImpl) ListActionArtifacts(owner, repo string, opts forgejo_sdk.ListActionArtifactsOption) ([]*models.ActionArtifact, error) {
	artifacts, _, err := p.client.ListActionArtifacts(owner, repo, opts)
	return artifacts, err
}

func (p *forgejoImpl) ListActionRunArtifacts(owner, repo string, runID int64, opts forgejo_sdk.ListActionArtifactsOption) ([]*models.ActionArtifact, error) {
	artifacts, _, err := p.client.ListActionRunArtifacts(owner, repo, runID, opts)
	return artifacts, err
}

func (p *forgejoImpl) GetActionArtifact(owner, repo string, artifactID int64) (*models.ActionArtifact, error) {
	artifact, _, err := p.client.GetActionArtifact(owner, repo, artifactID)
	return artifact, err
}

func (p *forgejoImpl) DownloadActionArtifact(owner, repo string, artifactID int64) (io.ReadCloser, error) {
	r, _, err := p.client.DownloadActionArtifact(owner, repo, artifactID)
	return r, err
}

func (p *forgejoImpl) DeleteActionArtifact(owner, repo string, artifactID int64) error {
	_, err := p.client.DeleteActionArtifact(owner, repo, artifactID)
	return err
}

func (p *forgejoImpl) ListActionTasks(owner, repo string, opts forgejo_sdk.ListActionTasksOption) ([]*models.ActionTask, error) {
	tasks, _, err := p.client.ListActionTasks(owner, repo, opts)
	return tasks, err
}

// Actions (dispatch)

func (p *forgejoImpl) DispatchWorkflow(owner, repo, workflowFilename string, opts forgejo_sdk.WorkflowDispatchOption) (*models.ActionRun, error) {
	run, _, err := p.client.WorkflowDispatch(owner, repo, workflowFilename, opts)
	return run, err
}

// Actions (runners)

func (p *forgejoImpl) ListRepoRunners(owner, repo string, opts forgejo_sdk.ListActionRunnersOption) ([]*models.ActionRunner, error) {
	runners, _, err := p.client.ListRepoRunners(owner, repo, opts)
	return runners, err
}

func (p *forgejoImpl) GetRepoRunner(owner, repo string, runnerID int64) (*models.ActionRunner, error) {
	runner, _, err := p.client.GetRepoRunner(owner, repo, runnerID)
	return runner, err
}

func (p *forgejoImpl) DeleteRepoRunner(owner, repo string, runnerID int64) error {
	_, err := p.client.DeleteRepoRunner(owner, repo, runnerID)
	return err
}

func (p *forgejoImpl) GetRepoRunnerRegistrationToken(owner, repo string) (*models.RegistrationToken, error) {
	token, _, err := p.client.GetRepoRunnerRegistrationToken(owner, repo)
	return token, err
}

// Actions (org scope)

func (p *forgejoImpl) ListOrgActionSecrets(org string, opts forgejo_sdk.ListOrgActionSecretOption) ([]*models.Secret, error) {
	secrets, _, err := p.client.ListOrgActionSecret(org, opts)
	return secrets, err
}

func (p *forgejoImpl) CreateOrgActionSecret(org string, opts forgejo_sdk.CreateSecretOption) error {
	_, err := p.client.CreateOrgActionSecret(org, opts)
	return err
}

func (p *forgejoImpl) DeleteOrgActionSecret(org, name string) error {
	_, err := p.client.DeleteOrgActionSecret(org, name)
	return err
}

func (p *forgejoImpl) ListOrgActionVariables(org string, opts forgejo_sdk.ListOrgActionVariablesOption) ([]*models.ActionVariable, error) {
	vars, _, err := p.client.ListOrgActionVariables(org, opts)
	return vars, err
}

func (p *forgejoImpl) GetOrgActionVariable(org, name string) (*models.ActionVariable, error) {
	v, _, err := p.client.GetOrgActionVariable(org, name)
	return v, err
}

func (p *forgejoImpl) CreateOrgActionVariable(org, name string, opts models.CreateVariableOption) error {
	_, err := p.client.CreateOrgActionVariable(org, name, opts)
	return err
}

func (p *forgejoImpl) DeleteOrgActionVariable(org, name string) error {
	_, err := p.client.DeleteOrgActionVariable(org, name)
	return err
}

func (p *forgejoImpl) ListOrgRunners(org string, opts forgejo_sdk.ListActionRunnersOption) ([]*models.ActionRunner, error) {
	runners, _, err := p.client.ListOrgRunners(org, opts)
	return runners, err
}

func (p *forgejoImpl) GetOrgRunner(org string, runnerID int64) (*models.ActionRunner, error) {
	runner, _, err := p.client.GetOrgRunner(org, runnerID)
	return runner, err
}

func (p *forgejoImpl) DeleteOrgRunner(org string, runnerID int64) error {
	_, err := p.client.DeleteOrgRunner(org, runnerID)
	return err
}

func (p *forgejoImpl) GetOrgRunnerRegistrationToken(org string) (*models.RegistrationToken, error) {
	token, _, err := p.client.GetOrgRunnerRegistrationToken(org)
	return token, err
}

func (p *forgejoImpl) SearchOrgRunnerJobs(org string, opts forgejo_sdk.SearchOrgRunnerJobsOption) ([]*models.ActionRunJob, error) {
	jobs, _, err := p.client.SearchOrgRunnerJobs(org, opts)
	return jobs, err
}

// Actions (user scope)

func (p *forgejoImpl) ListUserActionSecrets(opts forgejo_sdk.ListUserActionSecretOption) ([]*models.Secret, error) {
	secrets, _, err := p.client.ListUserActionSecret(opts)
	return secrets, err
}

func (p *forgejoImpl) CreateUserActionSecret(opts forgejo_sdk.CreateSecretOption) error {
	_, err := p.client.CreateUserActionSecret(opts)
	return err
}

func (p *forgejoImpl) DeleteUserActionSecret(name string) error {
	_, err := p.client.DeleteUserActionSecret(name)
	return err
}

func (p *forgejoImpl) ListUserActionVariables(opts forgejo_sdk.ListUserActionVariablesOption) ([]*models.ActionVariable, error) {
	vars, _, err := p.client.ListUserActionVariables(opts)
	return vars, err
}

func (p *forgejoImpl) GetUserActionVariable(name string) (*models.ActionVariable, error) {
	v, _, err := p.client.GetUserActionVariable(name)
	return v, err
}

func (p *forgejoImpl) CreateUserActionVariable(name string, opts models.CreateVariableOption) error {
	_, err := p.client.CreateUserActionVariable(name, opts)
	return err
}

func (p *forgejoImpl) DeleteUserActionVariable(name string) error {
	_, err := p.client.DeleteUserActionVariable(name)
	return err
}

func (p *forgejoImpl) ListUserRunners(opts forgejo_sdk.ListActionRunnersOption) ([]*models.ActionRunner, error) {
	runners, _, err := p.client.ListUserRunners(opts)
	return runners, err
}

func (p *forgejoImpl) GetUserRunner(runnerID int64) (*models.ActionRunner, error) {
	runner, _, err := p.client.GetUserRunner(runnerID)
	return runner, err
}

func (p *forgejoImpl) DeleteUserRunner(runnerID int64) error {
	_, err := p.client.DeleteUserRunner(runnerID)
	return err
}

func (p *forgejoImpl) GetMyRunnerRegistrationToken() (*models.RegistrationToken, error) {
	token, _, err := p.client.GetMyRunnerRegistrationToken()
	return token, err
}

func (p *forgejoImpl) SearchUserRunnerJobs(opts forgejo_sdk.SearchUserRunnerJobsOption) ([]*models.ActionRunJob, error) {
	jobs, _, err := p.client.SearchUserRunnerJobs(opts)
	return jobs, err
}
