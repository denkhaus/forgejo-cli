package pr

import (
	"context"
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
	"go.uber.org/mock/gomock"
)

func TestUpdateCmd(t *testing.T) {
	cmd := UpdateCmd()
	assert.Equal(t, "update", cmd.Name)
	assert.Equal(t, []string{"edit"}, cmd.Aliases)
	assert.Equal(t, "<pr-number>", cmd.ArgsUsage)

	flagNames := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			flagNames[n] = true
		}
	}
	assert.True(t, flagNames["repo"])
	assert.True(t, flagNames["title"])
	assert.True(t, flagNames["body"])
	assert.True(t, flagNames["body-file"], "--body-file flag must be registered")
	assert.True(t, flagNames["state"])
}

func TestPageListOptions(t *testing.T) {
	app := &cli.Command{
		Flags: []cli.Flag{
			&cli.IntFlag{Name: "page", Value: 2},
			&cli.IntFlag{Name: "limit", Value: 25},
		},
		Action: func(_ context.Context, cmd *cli.Command) error {
			opts := pageListOptions(cmd)
			assert.Equal(t, 2, opts.Page)
			assert.Equal(t, 25, opts.PageSize)
			return nil
		},
	}
	err := app.Run(context.Background(), []string{"pr"})
	assert.NoError(t, err)
}

func TestDoUpdate(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		body        string
		state       string
		setupMock   func(*mocks.MockForgejoService)
		expectError bool
	}{
		{
			name:  "update title only",
			title: "New title",
			body:  "",
			state: "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					UpdatePullRequest("owner", "repo", int64(42), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.EditPullRequestOption) (*models.PullRequest, error) {
						require.Equal(t, "New title", opts.Title)
						return &models.PullRequest{Index: 42, Title: "New title"}, nil
					})
			},
			expectError: false,
		},
		{
			name:  "update body only",
			title: "",
			body:  "New description",
			state: "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					UpdatePullRequest("owner", "repo", int64(42), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.EditPullRequestOption) (*models.PullRequest, error) {
						require.Equal(t, "New description", opts.Body)
						return &models.PullRequest{Index: 42, Body: "New description"}, nil
					})
			},
			expectError: false,
		},
		{
			name:  "update state to closed",
			title: "",
			body:  "",
			state: "closed",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					UpdatePullRequest("owner", "repo", int64(42), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.EditPullRequestOption) (*models.PullRequest, error) {
						require.NotNil(t, opts.State)
						require.Equal(t, forgejo_sdk.StateClosed, *opts.State)
						return &models.PullRequest{Index: 42, State: StateType(forgejo_sdk.StateClosed)}, nil
					})
			},
			expectError: false,
		},
		{
			name:  "update state to open",
			title: "",
			body:  "",
			state: "open",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					UpdatePullRequest("owner", "repo", int64(42), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.EditPullRequestOption) (*models.PullRequest, error) {
						require.NotNil(t, opts.State)
						require.Equal(t, forgejo_sdk.StateOpen, *opts.State)
						return &models.PullRequest{Index: 42, State: StateType(forgejo_sdk.StateOpen)}, nil
					})
			},
			expectError: false,
		},
		{
			name:  "update all fields",
			title: "Updated title",
			body:  "Updated body",
			state: "open",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					UpdatePullRequest("owner", "repo", int64(42), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.EditPullRequestOption) (*models.PullRequest, error) {
						require.Equal(t, "Updated title", opts.Title)
						require.Equal(t, "Updated body", opts.Body)
						require.NotNil(t, opts.State)
						require.Equal(t, forgejo_sdk.StateOpen, *opts.State)
						return &models.PullRequest{Index: 42, Title: "Updated title", Body: "Updated body", State: StateType(forgejo_sdk.StateOpen)}, nil
					})
			},
			expectError: false,
		},
		{
			name:        "no changes returns error",
			title:       "",
			body:        "",
			state:       "",
			setupMock:   func(m *mocks.MockForgejoService) {},
			expectError: true,
		},
		{
			name:  "update API error",
			title: "Error test",
			body:  "",
			state: "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					UpdatePullRequest("owner", "repo", int64(42), gomock.Any()).
					Return(nil, errors.New("API error"))
			},
			expectError: true,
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
				if tt.title == "" && tt.body == "" && tt.state == "" {
					// No changes error - no PrintError call
				} else {
					mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)
				}
			} else {
				mockOutput.EXPECT().Print(gomock.Any()).Return(nil)
			}

			var statePtr *string
			if tt.state != "" {
				state := tt.state
				statePtr = &state
			}

			var titlePtr *string
			if tt.title != "" {
				titlePtr = &tt.title
			}

			var bodyPtr *string
			if tt.body != "" {
				bodyPtr = &tt.body
			}

			err := doUpdate(mockOutput, mockSvc, "owner", "repo", 42, titlePtr, bodyPtr, statePtr)
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
