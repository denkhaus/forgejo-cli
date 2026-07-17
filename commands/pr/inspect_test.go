package pr

import (
	"context"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
	"go.uber.org/mock/gomock"
)

func TestInspectCmds(t *testing.T) {
	t.Run("commits definition", func(t *testing.T) {
		cmd := CommitsCmd()
		assert.Equal(t, "commits", cmd.Name)
		assert.Equal(t, "List commits in a pull request", cmd.Usage)
		assert.Equal(t, "<pr-number>", cmd.ArgsUsage)
	})

	t.Run("files definition", func(t *testing.T) {
		cmd := FilesCmd()
		assert.Equal(t, "files", cmd.Name)
		assert.Equal(t, "List changed files in a pull request", cmd.Usage)
		assert.Equal(t, "<pr-number>", cmd.ArgsUsage)
	})

	t.Run("reviews definition", func(t *testing.T) {
		cmd := ReviewsCmd()
		assert.Equal(t, "reviews", cmd.Name)
		assert.Equal(t, "List reviews on a pull request", cmd.Usage)
		assert.Equal(t, "<pr-number>", cmd.ArgsUsage)
	})

	t.Run("share common list flags", func(t *testing.T) {
		flags := prListFlags()
		names := map[string]bool{}
		for _, f := range flags {
			for _, n := range f.Names() {
				names[n] = true
			}
		}
		assert.True(t, names["repo"])
		assert.True(t, names["output"])
		assert.True(t, names["limit"])
		assert.True(t, names["page"])
	})
}

func TestDoListCommits(t *testing.T) {
	tests := []struct {
		name        string
		setupMock   func(*mocks.MockForgejoService)
		expectError bool
	}{
		{
			name: "list commits successfully",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					ListPRCommits("owner", "repo", int64(42), gomock.Any()).
					Return([]*models.Commit{
						{SHA: "abc123", Commit: &models.RepoCommit{Message: "First commit"}},
						{SHA: "def456", Commit: &models.RepoCommit{Message: "Second commit"}},
					}, nil)
			},
			expectError: false,
		},
		{
			name: "list commits error",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					ListPRCommits("owner", "repo", int64(42), gomock.Any()).
					Return(nil, assert.AnError)
			},
			expectError: true,
		},
		{
			name: "empty commits list",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					ListPRCommits("owner", "repo", int64(42), gomock.Any()).
					Return([]*models.Commit{}, nil)
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockSvc := mocks.NewMockForgejoService(ctrl)
			mockOutput := mocks.NewMockOutputService(ctrl)

			tt.setupMock(mockSvc)

			if tt.expectError {
				mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)
			} else {
				mockOutput.EXPECT().Print(gomock.Any()).Return(nil)
			}

			err := doListCommits(mockOutput, mockSvc, "owner", "repo", 42, forgejo_sdk.ListOptions{Page: 1, PageSize: 10})
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoListFiles(t *testing.T) {
	tests := []struct {
		name        string
		setupMock   func(*mocks.MockForgejoService)
		expectError bool
	}{
		{
			name: "list files successfully",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					ListPRFiles("owner", "repo", int64(42), gomock.Any()).
					Return([]*models.ChangedFile{
						{Filename: "main.go", Status: "modified"},
						{Filename: "README.md", Status: "added"},
					}, nil)
			},
			expectError: false,
		},
		{
			name: "list files error",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					ListPRFiles("owner", "repo", int64(42), gomock.Any()).
					Return(nil, assert.AnError)
			},
			expectError: true,
		},
		{
			name: "empty files list",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					ListPRFiles("owner", "repo", int64(42), gomock.Any()).
					Return([]*models.ChangedFile{}, nil)
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockSvc := mocks.NewMockForgejoService(ctrl)
			mockOutput := mocks.NewMockOutputService(ctrl)

			tt.setupMock(mockSvc)

			if tt.expectError {
				mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)
			} else {
				mockOutput.EXPECT().Print(gomock.Any()).Return(nil)
			}

			err := doListFiles(mockOutput, mockSvc, "owner", "repo", 42, forgejo_sdk.ListOptions{Page: 1, PageSize: 10})
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoListReviews(t *testing.T) {
	tests := []struct {
		name        string
		setupMock   func(*mocks.MockForgejoService)
		expectError bool
	}{
		{
			name: "list reviews successfully",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					ListPRReviews("owner", "repo", int64(42), gomock.Any()).
					Return([]*models.PullReview{
						{ID: 1, User: &models.User{UserName: "reviewer1"}, State: "approved"},
						{ID: 2, User: &models.User{UserName: "reviewer2"}, State: "pending"},
					}, nil)
			},
			expectError: false,
		},
		{
			name: "list reviews error",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					ListPRReviews("owner", "repo", int64(42), gomock.Any()).
					Return(nil, assert.AnError)
			},
			expectError: true,
		},
		{
			name: "empty reviews list",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					ListPRReviews("owner", "repo", int64(42), gomock.Any()).
					Return([]*models.PullReview{}, nil)
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockSvc := mocks.NewMockForgejoService(ctrl)
			mockOutput := mocks.NewMockOutputService(ctrl)

			tt.setupMock(mockSvc)

			if tt.expectError {
				mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)
			} else {
				mockOutput.EXPECT().Print(gomock.Any()).Return(nil)
			}

			err := doListReviews(mockOutput, mockSvc, "owner", "repo", 42, forgejo_sdk.ListOptions{Page: 1, PageSize: 10})
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestApplyOutput(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOutput := mocks.NewMockOutputService(ctrl)
	mockOutput.EXPECT().SetFormat(gomock.Any()).Return()
	mockOutput.EXPECT().SetFields(gomock.Any()).Return()

	// Create a test command with the required flags
	testCmd := &cli.Command{
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "output"},
			&cli.StringFlag{Name: "fields"},
		},
		Action: func(_ context.Context, cmd *cli.Command) error {
			applyOutput(cmd, mockOutput)
			return nil
		},
	}

	// Set flag values via environment for testing
	// We'll simulate this by running the command with flags
	err := testCmd.Run(context.Background(), []string{"test", "--output=json", "--fields=title,state"})
	require.NoError(t, err)
}
