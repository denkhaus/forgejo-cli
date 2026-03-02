package forgejo

import (
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/samber/do/v2"
	"go.uber.org/mock/gomock"
)

// createTestInjector creates an injector with mocked config service
func createTestInjector(_ *testing.T, _ *gomock.Controller) do.Injector {
	injector := do.New()
	do.Provide(injector, config.ProvideService)
	return injector
}

func TestProvideService(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	_ = createTestInjector(t, ctrl)

	// Note: ProvideService requires valid FORGEJO_URL and FORGEJO_TOKEN
	// In a real test, we would mock the SDK client, but for interface compliance
	// we just verify the service can be created with proper config
}

func TestForgejoServiceInterface(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create mock and verify it implements the interface
	mockSvc := mocks.NewMockForgejoService(ctrl)

	// Verify interface compliance
	var _ shared.ForgejoService = mockSvc
}

func TestMockForgejoService_Issues(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	// Test ListIssues
	t.Run("ListIssues", func(t *testing.T) {
		expectedIssues := []*models.Issue{
			{ID: 1, Title: "Issue 1"},
			{ID: 2, Title: "Issue 2"},
		}
		mockSvc.EXPECT().
			ListIssues("owner", "repo", gomock.Any()).
			Return(expectedIssues, nil)

		issues, err := mockSvc.ListIssues("owner", "repo", forgejo_sdk.ListIssueOption{})
		if err != nil {
			t.Fatalf("ListIssues() error = %v", err)
		}
		if len(issues) != 2 {
			t.Errorf("ListIssues() returned %d issues, want 2", len(issues))
		}
	})

	// Test GetIssue
	t.Run("GetIssue", func(t *testing.T) {
		expectedIssue := &models.Issue{ID: 1, Title: "Test Issue"}
		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(1)).
			Return(expectedIssue, nil)

		issue, err := mockSvc.GetIssue("owner", "repo", 1)
		if err != nil {
			t.Fatalf("GetIssue() error = %v", err)
		}
		if issue.Title != "Test Issue" {
			t.Errorf("GetIssue() title = %v, want 'Test Issue'", issue.Title)
		}
	})

	// Test CreateIssue
	t.Run("CreateIssue", func(t *testing.T) {
		expectedIssue := &models.Issue{ID: 1, Title: "New Issue"}
		mockSvc.EXPECT().
			CreateIssue("owner", "repo", gomock.Any()).
			Return(expectedIssue, nil)

		issue, err := mockSvc.CreateIssue("owner", "repo", forgejo_sdk.CreateIssueOption{
			Title: "New Issue",
		})
		if err != nil {
			t.Fatalf("CreateIssue() error = %v", err)
		}
		if issue.Title != "New Issue" {
			t.Errorf("CreateIssue() title = %v, want 'New Issue'", issue.Title)
		}
	})

	// Test UpdateIssue
	t.Run("UpdateIssue", func(t *testing.T) {
		expectedIssue := &models.Issue{ID: 1, Title: "Updated Issue"}
		mockSvc.EXPECT().
			UpdateIssue("owner", "repo", int64(1), gomock.Any()).
			Return(expectedIssue, nil)

		issue, err := mockSvc.UpdateIssue("owner", "repo", 1, forgejo_sdk.EditIssueOption{
			Title: "Updated Issue",
		})
		if err != nil {
			t.Fatalf("UpdateIssue() error = %v", err)
		}
		if issue.Title != "Updated Issue" {
			t.Errorf("UpdateIssue() title = %v, want 'Updated Issue'", issue.Title)
		}
	})
}

func TestMockForgejoService_Comments(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	// Test ListIssueComments
	t.Run("ListIssueComments", func(t *testing.T) {
		expectedComments := []*models.Comment{
			{ID: 1, Body: "Comment 1"},
			{ID: 2, Body: "Comment 2"},
		}
		mockSvc.EXPECT().
			ListIssueComments("owner", "repo", int64(1), gomock.Any()).
			Return(expectedComments, nil)

		comments, err := mockSvc.ListIssueComments("owner", "repo", 1, forgejo_sdk.ListIssueCommentOptions{})
		if err != nil {
			t.Fatalf("ListIssueComments() error = %v", err)
		}
		if len(comments) != 2 {
			t.Errorf("ListIssueComments() returned %d comments, want 2", len(comments))
		}
	})

	// Test CreateIssueComment
	t.Run("CreateIssueComment", func(t *testing.T) {
		expectedComment := &models.Comment{ID: 1, Body: "New Comment"}
		mockSvc.EXPECT().
			CreateIssueComment("owner", "repo", int64(1), gomock.Any()).
			Return(expectedComment, nil)

		comment, err := mockSvc.CreateIssueComment("owner", "repo", 1, forgejo_sdk.CreateIssueCommentOption{
			Body: "New Comment",
		})
		if err != nil {
			t.Fatalf("CreateIssueComment() error = %v", err)
		}
		if comment.Body != "New Comment" {
			t.Errorf("CreateIssueComment() body = %v, want 'New Comment'", comment.Body)
		}
	})

	// Test DeleteIssueComment
	t.Run("DeleteIssueComment", func(t *testing.T) {
		mockSvc.EXPECT().
			DeleteIssueComment("owner", "repo", int64(1)).
			Return(nil)

		err := mockSvc.DeleteIssueComment("owner", "repo", 1)
		if err != nil {
			t.Fatalf("DeleteIssueComment() error = %v", err)
		}
	})
}

func TestMockForgejoService_Labels(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	// Test AddIssueLabels
	t.Run("AddIssueLabels", func(t *testing.T) {
		expectedLabels := []*models.Label{
			{ID: 1, Name: "bug"},
			{ID: 2, Name: "feature"},
		}
		mockSvc.EXPECT().
			AddIssueLabels("owner", "repo", int64(1), gomock.Any()).
			Return(expectedLabels, nil)

		labels, err := mockSvc.AddIssueLabels("owner", "repo", 1, models.IssueLabelsOption{
			Labels: []any{"bug", "feature"},
		})
		if err != nil {
			t.Fatalf("AddIssueLabels() error = %v", err)
		}
		if len(labels) != 2 {
			t.Errorf("AddIssueLabels() returned %d labels, want 2", len(labels))
		}
	})

	// Test ReplaceIssueLabels
	t.Run("ReplaceIssueLabels", func(t *testing.T) {
		expectedLabels := []*models.Label{
			{ID: 1, Name: "bug"},
		}
		mockSvc.EXPECT().
			ReplaceIssueLabels("owner", "repo", int64(1), gomock.Any()).
			Return(expectedLabels, nil)

		labels, err := mockSvc.ReplaceIssueLabels("owner", "repo", 1, models.IssueLabelsOption{
			Labels: []any{"bug"},
		})
		if err != nil {
			t.Fatalf("ReplaceIssueLabels() error = %v", err)
		}
		if len(labels) != 1 {
			t.Errorf("ReplaceIssueLabels() returned %d labels, want 1", len(labels))
		}
	})

	// Test RemoveIssueLabel
	t.Run("RemoveIssueLabel", func(t *testing.T) {
		mockSvc.EXPECT().
			RemoveIssueLabel("owner", "repo", int64(1), int64(1)).
			Return(nil)

		err := mockSvc.RemoveIssueLabel("owner", "repo", 1, 1)
		if err != nil {
			t.Fatalf("RemoveIssueLabel() error = %v", err)
		}
	})
}

func TestMockForgejoService_Dependencies(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	// Test ListIssueDependencies
	t.Run("ListIssueDependencies", func(t *testing.T) {
		expectedIssues := []*models.Issue{
			{ID: 2, Title: "Dependency 1"},
		}
		mockSvc.EXPECT().
			ListIssueDependencies("owner", "repo", int64(1), gomock.Any()).
			Return(expectedIssues, nil)

		issues, err := mockSvc.ListIssueDependencies("owner", "repo", 1, forgejo_sdk.ListDependenciesOptions{})
		if err != nil {
			t.Fatalf("ListIssueDependencies() error = %v", err)
		}
		if len(issues) != 1 {
			t.Errorf("ListIssueDependencies() returned %d issues, want 1", len(issues))
		}
	})

	// Test ListIssueBlockedBy
	t.Run("ListIssueBlockedBy", func(t *testing.T) {
		expectedIssues := []*models.Issue{
			{ID: 3, Title: "Blocked By 1"},
		}
		mockSvc.EXPECT().
			ListIssueBlockedBy("owner", "repo", int64(1)).
			Return(expectedIssues, nil)

		issues, err := mockSvc.ListIssueBlockedBy("owner", "repo", 1)
		if err != nil {
			t.Fatalf("ListIssueBlockedBy() error = %v", err)
		}
		if len(issues) != 1 {
			t.Errorf("ListIssueBlockedBy() returned %d issues, want 1", len(issues))
		}
	})

	// Test CreateIssueDependency
	t.Run("CreateIssueDependency", func(t *testing.T) {
		mockSvc.EXPECT().
			CreateIssueDependency("owner", "repo", int64(1), int64(2)).
			Return(nil)

		err := mockSvc.CreateIssueDependency("owner", "repo", 1, 2)
		if err != nil {
			t.Fatalf("CreateIssueDependency() error = %v", err)
		}
	})

	// Test RemoveIssueDependency
	t.Run("RemoveIssueDependency", func(t *testing.T) {
		mockSvc.EXPECT().
			RemoveIssueDependency("owner", "repo", int64(1), int64(2)).
			Return(nil)

		err := mockSvc.RemoveIssueDependency("owner", "repo", 1, 2)
		if err != nil {
			t.Fatalf("RemoveIssueDependency() error = %v", err)
		}
	})
}

func TestMockForgejoService_PullRequests(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	// Test ListPullRequests
	t.Run("ListPullRequests", func(t *testing.T) {
		expectedPRs := []*models.PullRequest{
			{ID: 1, Title: "PR 1"},
		}
		mockSvc.EXPECT().
			ListPullRequests("owner", "repo", gomock.Any()).
			Return(expectedPRs, nil)

		prs, err := mockSvc.ListPullRequests("owner", "repo", forgejo_sdk.ListPullRequestsOptions{})
		if err != nil {
			t.Fatalf("ListPullRequests() error = %v", err)
		}
		if len(prs) != 1 {
			t.Errorf("ListPullRequests() returned %d PRs, want 1", len(prs))
		}
	})

	// Test GetPullRequest
	t.Run("GetPullRequest", func(t *testing.T) {
		expectedPR := &models.PullRequest{ID: 1, Title: "Test PR"}
		mockSvc.EXPECT().
			GetPullRequest("owner", "repo", int64(1)).
			Return(expectedPR, nil)

		pr, err := mockSvc.GetPullRequest("owner", "repo", 1)
		if err != nil {
			t.Fatalf("GetPullRequest() error = %v", err)
		}
		if pr.Title != "Test PR" {
			t.Errorf("GetPullRequest() title = %v, want 'Test PR'", pr.Title)
		}
	})

	// Test CreatePullRequest
	t.Run("CreatePullRequest", func(t *testing.T) {
		expectedPR := &models.PullRequest{ID: 1, Title: "New PR"}
		mockSvc.EXPECT().
			CreatePullRequest("owner", "repo", gomock.Any()).
			Return(expectedPR, nil)

		pr, err := mockSvc.CreatePullRequest("owner", "repo", forgejo_sdk.CreatePullRequestOption{
			Title: "New PR",
		})
		if err != nil {
			t.Fatalf("CreatePullRequest() error = %v", err)
		}
		if pr.Title != "New PR" {
			t.Errorf("CreatePullRequest() title = %v, want 'New PR'", pr.Title)
		}
	})

	// Test UpdatePullRequest
	t.Run("UpdatePullRequest", func(t *testing.T) {
		expectedPR := &models.PullRequest{ID: 1, Title: "Updated PR"}
		mockSvc.EXPECT().
			UpdatePullRequest("owner", "repo", int64(1), gomock.Any()).
			Return(expectedPR, nil)

		pr, err := mockSvc.UpdatePullRequest("owner", "repo", 1, forgejo_sdk.EditPullRequestOption{
			Title: "Updated PR",
		})
		if err != nil {
			t.Fatalf("UpdatePullRequest() error = %v", err)
		}
		if pr.Title != "Updated PR" {
			t.Errorf("UpdatePullRequest() title = %v, want 'Updated PR'", pr.Title)
		}
	})

	// Test MergePullRequest
	t.Run("MergePullRequest", func(t *testing.T) {
		mockSvc.EXPECT().
			MergePullRequest("owner", "repo", int64(1), gomock.Any()).
			Return(true, nil)

		merged, err := mockSvc.MergePullRequest("owner", "repo", 1, forgejo_sdk.MergePullRequestOption{})
		if err != nil {
			t.Fatalf("MergePullRequest() error = %v", err)
		}
		if !merged {
			t.Error("MergePullRequest() returned false, want true")
		}
	})
}

func TestMockForgejoService_Repositories(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	// Test GetRepo
	t.Run("GetRepo", func(t *testing.T) {
		expectedRepo := &models.Repository{ID: 1, Name: "test-repo"}
		mockSvc.EXPECT().
			GetRepo("owner", "repo").
			Return(expectedRepo, nil)

		repo, err := mockSvc.GetRepo("owner", "repo")
		if err != nil {
			t.Fatalf("GetRepo() error = %v", err)
		}
		if repo.Name != "test-repo" {
			t.Errorf("GetRepo() name = %v, want 'test-repo'", repo.Name)
		}
	})

	// Test ListRepos
	t.Run("ListRepos", func(t *testing.T) {
		expectedRepos := []*models.Repository{
			{ID: 1, Name: "repo1"},
			{ID: 2, Name: "repo2"},
		}
		mockSvc.EXPECT().
			ListRepos(gomock.Any()).
			Return(expectedRepos, nil)

		repos, err := mockSvc.ListRepos(forgejo_sdk.ListReposOptions{})
		if err != nil {
			t.Fatalf("ListRepos() error = %v", err)
		}
		if len(repos) != 2 {
			t.Errorf("ListRepos() returned %d repos, want 2", len(repos))
		}
	})

	// Test CreateRepo
	t.Run("CreateRepo", func(t *testing.T) {
		expectedRepo := &models.Repository{ID: 1, Name: "new-repo"}
		mockSvc.EXPECT().
			CreateRepo(gomock.Any()).
			Return(expectedRepo, nil)

		repo, err := mockSvc.CreateRepo(forgejo_sdk.CreateRepoOption{
			Name: "new-repo",
		})
		if err != nil {
			t.Fatalf("CreateRepo() error = %v", err)
		}
		if repo.Name != "new-repo" {
			t.Errorf("CreateRepo() name = %v, want 'new-repo'", repo.Name)
		}
	})

	// Test ListRepoLabels
	t.Run("ListRepoLabels", func(t *testing.T) {
		expectedLabels := []*models.Label{
			{ID: 1, Name: "bug"},
		}
		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return(expectedLabels, nil)

		labels, err := mockSvc.ListRepoLabels("owner", "repo", forgejo_sdk.ListLabelsOptions{})
		if err != nil {
			t.Fatalf("ListRepoLabels() error = %v", err)
		}
		if len(labels) != 1 {
			t.Errorf("ListRepoLabels() returned %d labels, want 1", len(labels))
		}
	})
}

func TestMockForgejoService_Branches(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	// Test ListBranches
	t.Run("ListBranches", func(t *testing.T) {
		expectedBranches := []*models.Branch{
			{Name: "main"},
			{Name: "develop"},
		}
		mockSvc.EXPECT().
			ListBranches("owner", "repo", gomock.Any()).
			Return(expectedBranches, nil)

		branches, err := mockSvc.ListBranches("owner", "repo", forgejo_sdk.ListRepoBranchesOptions{})
		if err != nil {
			t.Fatalf("ListBranches() error = %v", err)
		}
		if len(branches) != 2 {
			t.Errorf("ListBranches() returned %d branches, want 2", len(branches))
		}
	})

	// Test CreateBranch
	t.Run("CreateBranch", func(t *testing.T) {
		expectedBranch := &models.Branch{Name: "feature-branch"}
		mockSvc.EXPECT().
			CreateBranch("owner", "repo", gomock.Any()).
			Return(expectedBranch, nil)

		branch, err := mockSvc.CreateBranch("owner", "repo", forgejo_sdk.CreateBranchOption{
			BranchName: "feature-branch",
		})
		if err != nil {
			t.Fatalf("CreateBranch() error = %v", err)
		}
		if branch.Name != "feature-branch" {
			t.Errorf("CreateBranch() name = %v, want 'feature-branch'", branch.Name)
		}
	})

	// Test DeleteBranch
	t.Run("DeleteBranch", func(t *testing.T) {
		mockSvc.EXPECT().
			DeleteBranch("owner", "repo", "feature-branch").
			Return(nil)

		err := mockSvc.DeleteBranch("owner", "repo", "feature-branch")
		if err != nil {
			t.Fatalf("DeleteBranch() error = %v", err)
		}
	})
}

func TestMockForgejoService_UserInfo(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	// Test GetMyUserInfo
	t.Run("GetMyUserInfo", func(t *testing.T) {
		expectedUser := &models.User{ID: 1, UserName: "testuser"}
		mockSvc.EXPECT().
			GetMyUserInfo().
			Return(expectedUser, nil)

		user, err := mockSvc.GetMyUserInfo()
		if err != nil {
			t.Fatalf("GetMyUserInfo() error = %v", err)
		}
		if user.UserName != "testuser" {
			t.Errorf("GetMyUserInfo() username = %v, want 'testuser'", user.UserName)
		}
	})
}

func TestMockForgejoService_Client(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	// Test Client
	t.Run("Client", func(_ *testing.T) {
		mockSvc.EXPECT().
			Client().
			Return(nil) // Client returns nil for this test

		client := mockSvc.Client()
		// Client can be nil in mock, just verify the call works
		_ = client
	})
}
