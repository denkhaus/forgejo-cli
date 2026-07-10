package issue

import (
	"context"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
	"go.uber.org/mock/gomock"
)

func TestDepsCmd(t *testing.T) {
	t.Run("command definition", func(t *testing.T) {
		cmd := DepsCmd()
		assert.Equal(t, "deps", cmd.Name)
		assert.Equal(t, "Manage issue dependencies", cmd.Usage)
		// deps is a subcommand group: view, add, remove, clear
		assert.Len(t, cmd.Commands, 4)
		names := map[string]bool{}
		for _, sub := range cmd.Commands {
			names[sub.Name] = true
		}
		assert.True(t, names["view"])
		assert.True(t, names["add"])
		assert.True(t, names["remove"])
		assert.True(t, names["clear"])
	})
}

func TestCollectDependencyIDs(t *testing.T) {
	t.Run("parses positional and flag deps", func(t *testing.T) {
		app := &cli.Command{
			Flags: []cli.Flag{
				&cli.StringSliceFlag{Name: "depends-on"},
			},
			Action: func(_ context.Context, cmd *cli.Command) error {
				ids, err := collectDependencyIDs(cmd)
				assert.NoError(t, err)
				assert.Equal(t, []int64{2, 3, 4}, ids)
				return nil
			},
		}
		_ = app.Run(context.Background(), []string{"issue", "1", "2", "3", "--depends-on", "4"})
	})
}

func TestShowSimpleDeps(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := mocks.NewMockOutputService(ctrl)

	t.Run("simple deps returns data", func(t *testing.T) {
		mockSvc.EXPECT().
			GetDependencies("owner", "repo", int64(1)).
			Return(&shared.Dependencies{
				BlockedBy: []int64{2, 3},
				Blocking:  []int64{4},
			}, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			DoAndReturn(func(data any) error {
				m, ok := data.(map[string]any)
				assert.True(t, ok, "expected map[string]any")
				assert.Equal(t, int64(1), m["num"])
				deps, ok := m["deps"].(map[string]any)
				assert.True(t, ok, "expected deps to be map[string]any")
				assert.Equal(t, []int64{2, 3}, deps["blocked_by"])
				assert.Equal(t, []int64{4}, deps["blocking"])
				return nil
			})

		err := showSimpleDeps(mockOutput, mockSvc, "owner", "repo", 1)
		assert.NoError(t, err)
	})

	t.Run("simple deps with empty dependencies", func(t *testing.T) {
		mockSvc.EXPECT().
			GetDependencies("owner", "repo", int64(1)).
			Return(&shared.Dependencies{
				BlockedBy: []int64{},
				Blocking:  []int64{},
			}, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			DoAndReturn(func(data any) error {
				m, ok := data.(map[string]any)
				assert.True(t, ok, "expected map[string]any")
				assert.Equal(t, int64(1), m["num"])
				deps, ok := m["deps"].(map[string]any)
				assert.True(t, ok, "expected deps to be map[string]any")
				assert.Equal(t, []int64{}, deps["blocked_by"])
				assert.Equal(t, []int64{}, deps["blocking"])
				return nil
			})

		err := showSimpleDeps(mockOutput, mockSvc, "owner", "repo", 1)
		assert.NoError(t, err)
	})

	t.Run("simple deps API error", func(t *testing.T) {
		mockSvc.EXPECT().
			GetDependencies("owner", "repo", int64(1)).
			Return(nil, assert.AnError)

		mockOutput.EXPECT().
			PrintError(assert.AnError)

		err := showSimpleDeps(mockOutput, mockSvc, "owner", "repo", 1)
		assert.Error(t, err)
	})
}

func TestShowDeepDeps(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := mocks.NewMockOutputService(ctrl)

	t.Run("deep deps returns full chain", func(t *testing.T) {
		mockSvc.EXPECT().
			ListIssueDependencies("owner", "repo", int64(1), gomock.Any()).
			Return([]*models.Issue{
				{Index: 2, State: models.StateType(forgejo_sdk.StateOpen), Title: "Blocker 1"},
				{Index: 3, State: models.StateType(forgejo_sdk.StateClosed), Title: "Blocker 2"},
			}, nil)

		mockSvc.EXPECT().
			ListIssueBlockedBy("owner", "repo", int64(1)).
			Return([]*models.Issue{
				{Index: 4, State: models.StateType(forgejo_sdk.StateOpen), Title: "Blocked Issue"},
			}, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			DoAndReturn(func(data any) error {
				m, ok := data.(map[string]any)
				assert.True(t, ok, "expected map[string]any")
				assert.Equal(t, int64(1), m["num"])
				deps, ok := m["deps"].(map[string]any)
				assert.True(t, ok, "expected deps to be map[string]any")
				blockedBy, ok := deps["blocked_by"].([]map[string]any)
				assert.True(t, ok, "expected blocked_by to be []map[string]any")
				assert.Len(t, blockedBy, 2)
				assert.Equal(t, int64(2), blockedBy[0]["num"])
				assert.Equal(t, "open", blockedBy[0]["state"])
				return nil
			})

		err := showDeepDeps(mockOutput, mockSvc, "owner", "repo", 1)
		assert.NoError(t, err)
	})

	t.Run("deep deps with empty results", func(t *testing.T) {
		mockSvc.EXPECT().
			ListIssueDependencies("owner", "repo", int64(1), gomock.Any()).
			Return([]*models.Issue{}, nil)

		mockSvc.EXPECT().
			ListIssueBlockedBy("owner", "repo", int64(1)).
			Return([]*models.Issue{}, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			DoAndReturn(func(data any) error {
				m, ok := data.(map[string]any)
				assert.True(t, ok, "expected map[string]any")
				assert.Equal(t, int64(1), m["num"])
				deps, ok := m["deps"].(map[string]any)
				assert.True(t, ok, "expected deps to be map[string]any")
				blockedBy, ok := deps["blocked_by"].([]map[string]any)
				assert.True(t, ok, "expected blocked_by to be []map[string]any")
				blocking, ok := deps["blocking"].([]map[string]any)
				assert.True(t, ok, "expected blocking to be []map[string]any")
				assert.Len(t, blockedBy, 0)
				assert.Len(t, blocking, 0)
				return nil
			})

		err := showDeepDeps(mockOutput, mockSvc, "owner", "repo", 1)
		assert.NoError(t, err)
	})

	t.Run("deep deps ListIssueDependencies error", func(t *testing.T) {
		mockSvc.EXPECT().
			ListIssueDependencies("owner", "repo", int64(1), gomock.Any()).
			Return(nil, assert.AnError)

		mockOutput.EXPECT().
			PrintError(assert.AnError)

		err := showDeepDeps(mockOutput, mockSvc, "owner", "repo", 1)
		assert.Error(t, err)
	})

	t.Run("deep deps ListIssueBlockedBy error", func(t *testing.T) {
		mockSvc.EXPECT().
			ListIssueDependencies("owner", "repo", int64(1), gomock.Any()).
			Return([]*models.Issue{}, nil)

		mockSvc.EXPECT().
			ListIssueBlockedBy("owner", "repo", int64(1)).
			Return(nil, assert.AnError)

		mockOutput.EXPECT().
			PrintError(assert.AnError)

		err := showDeepDeps(mockOutput, mockSvc, "owner", "repo", 1)
		assert.Error(t, err)
	})
}
