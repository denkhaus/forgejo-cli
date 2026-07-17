package org

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformCreateOrg(t *testing.T) {
	t.Run("create org with all fields", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedOrg := defaultOrg(1, "testorg")

		mockSvc.EXPECT().
			CreateOrg(gomock.Any()).
			DoAndReturn(func(opts forgejo_sdk.CreateOrgOption) (*models.Organization, error) {
				require.Equal(t, "testorg", opts.Name)
				require.Equal(t, "Test Org", opts.FullName)
				require.Equal(t, "Test description", opts.Description)
				require.Equal(t, forgejo_sdk.VisibleType("public"), opts.Visibility)
				return expectedOrg, nil
			})

		err := performCreateOrg(mockOutput, mockSvc, "testorg", "Test Org", "Test description", "public")
		require.NoError(t, err)
	})

	t.Run("create org with minimal fields", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedOrg := defaultOrg(2, "minimalorg")

		mockSvc.EXPECT().
			CreateOrg(gomock.Any()).
			DoAndReturn(func(opts forgejo_sdk.CreateOrgOption) (*models.Organization, error) {
				require.Equal(t, "minimalorg", opts.Name)
				require.Equal(t, "", opts.FullName)
				require.Equal(t, "", opts.Description)
				return expectedOrg, nil
			})

		err := performCreateOrg(mockOutput, mockSvc, "minimalorg", "", "", "")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateOrg(gomock.Any()).
			Return(nil, errors.New("unauthorized"))

		err := performCreateOrg(mockOutput, mockSvc, "testorg", "Test Org", "Test description", "public")
		require.Error(t, err)
	})

	t.Run("handles private visibility", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedOrg := defaultOrg(3, "privateorg")

		mockSvc.EXPECT().
			CreateOrg(gomock.Any()).
			DoAndReturn(func(opts forgejo_sdk.CreateOrgOption) (*models.Organization, error) {
				require.Equal(t, forgejo_sdk.VisibleType("private"), opts.Visibility)
				return expectedOrg, nil
			})

		err := performCreateOrg(mockOutput, mockSvc, "privateorg", "Private Org", "Private description", "private")
		require.NoError(t, err)
	})

	t.Run("handles limited visibility", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedOrg := defaultOrg(4, "limitedorg")

		mockSvc.EXPECT().
			CreateOrg(gomock.Any()).
			DoAndReturn(func(opts forgejo_sdk.CreateOrgOption) (*models.Organization, error) {
				require.Equal(t, forgejo_sdk.VisibleType("limited"), opts.Visibility)
				return expectedOrg, nil
			})

		err := performCreateOrg(mockOutput, mockSvc, "limitedorg", "Limited Org", "Limited description", "limited")
		require.NoError(t, err)
	})
}

// defaultOrg creates a minimal org fixture.
func defaultOrg(id int64, username string) *models.Organization {
	return &models.Organization{
		ID:       id,
		UserName: username,
		FullName: username + " Organization",
	}
}

// defaultTeam creates a minimal team fixture.
func defaultTeam(id int64, name string) *models.Team {
	return &models.Team{
		ID:   id,
		Name: name,
	}
}

func TestPerformListOrgs(t *testing.T) {
	t.Run("list orgs successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedOrgs := []*models.Organization{
			defaultOrg(1, "org1"),
			defaultOrg(2, "org2"),
		}

		mockSvc.EXPECT().
			ListOrgs(gomock.Any()).
			Return(expectedOrgs, nil)

		err := performListOrgs(mockOutput, mockSvc, 1, 10)
		require.NoError(t, err)
	})

	t.Run("handles empty org list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgs(gomock.Any()).
			Return([]*models.Organization{}, nil)

		err := performListOrgs(mockOutput, mockSvc, 1, 10)
		require.NoError(t, err)
	})

	t.Run("handles nil org slice", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgs(gomock.Any()).
			Return(nil, nil)

		err := performListOrgs(mockOutput, mockSvc, 1, 10)
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgs(gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListOrgs(mockOutput, mockSvc, 1, 10)
		require.Error(t, err)
	})

	t.Run("uses pagination options correctly", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgs(gomock.Any()).
			DoAndReturn(func(opts forgejo_sdk.ListOrgsOptions) ([]*models.Organization, error) {
				require.Equal(t, 2, opts.Page)
				require.Equal(t, 25, opts.PageSize)
				return []*models.Organization{defaultOrg(1, "org1")}, nil
			})

		err := performListOrgs(mockOutput, mockSvc, 2, 25)
		require.NoError(t, err)
	})
}

func TestPerformShowOrg(t *testing.T) {
	t.Run("show org successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedOrg := defaultOrg(123, "testorg")

		mockSvc.EXPECT().
			GetOrg("testorg").
			Return(expectedOrg, nil)

		err := performShowOrg(mockOutput, mockSvc, "testorg")
		require.NoError(t, err)
	})

	t.Run("GetOrg propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetOrg("nonexistent").
			Return(nil, errors.New("org not found"))

		err := performShowOrg(mockOutput, mockSvc, "nonexistent")
		require.Error(t, err)
	})

	t.Run("handles nil org gracefully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetOrg("empty").
			Return(nil, nil)

		err := performShowOrg(mockOutput, mockSvc, "empty")
		require.NoError(t, err)
	})
}

func TestPerformDeleteOrg(t *testing.T) {
	t.Run("delete org successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteOrg("testorg").
			Return(nil)

		err := performDeleteOrg(mockOutput, mockSvc, "testorg")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteOrg("testorg").
			Return(errors.New("unauthorized"))

		err := performDeleteOrg(mockOutput, mockSvc, "testorg")
		require.Error(t, err)
	})
}

func TestPerformRenameOrg(t *testing.T) {
	t.Run("rename org successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			RenameOrg("oldname", gomock.Any()).
			DoAndReturn(func(_ string, opts models.RenameOrgOption) error {
				require.NotNil(t, opts.NewName)
				require.Equal(t, "newname", *opts.NewName)
				return nil
			})

		err := performRenameOrg(mockOutput, mockSvc, "oldname", "newname")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			RenameOrg("testorg", gomock.Any()).
			Return(errors.New("forbidden"))

		err := performRenameOrg(mockOutput, mockSvc, "testorg", "newname")
		require.Error(t, err)
	})
}

func TestPerformListOrgMembers(t *testing.T) {
	t.Run("list members successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedMembers := []*models.User{
			{ID: 1, UserName: "user1"},
			{ID: 2, UserName: "user2"},
		}

		mockSvc.EXPECT().
			ListOrgMembers("testorg", gomock.Any()).
			Return(expectedMembers, nil)

		err := performListOrgMembers(mockOutput, mockSvc, "testorg")
		require.NoError(t, err)
	})

	t.Run("handles empty members list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgMembers("testorg", gomock.Any()).
			Return([]*models.User{}, nil)

		err := performListOrgMembers(mockOutput, mockSvc, "testorg")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgMembers("testorg", gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListOrgMembers(mockOutput, mockSvc, "testorg")
		require.Error(t, err)
	})
}

func TestPerformListOrgRepos(t *testing.T) {
	t.Run("list repos successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedRepos := []*models.Repository{
			{ID: 1, Name: "repo1"},
			{ID: 2, Name: "repo2"},
		}

		mockSvc.EXPECT().
			ListOrgRepos("testorg", gomock.Any()).
			Return(expectedRepos, nil)

		err := performListOrgRepos(mockOutput, mockSvc, "testorg")
		require.NoError(t, err)
	})

	t.Run("handles empty repos list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgRepos("testorg", gomock.Any()).
			Return([]*models.Repository{}, nil)

		err := performListOrgRepos(mockOutput, mockSvc, "testorg")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgRepos("testorg", gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListOrgRepos(mockOutput, mockSvc, "testorg")
		require.Error(t, err)
	})
}

func TestPerformListTeams(t *testing.T) {
	t.Run("list teams successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedTeams := []*models.Team{
			defaultTeam(1, "devs"),
			defaultTeam(2, "admins"),
		}

		mockSvc.EXPECT().
			ListOrgTeams("testorg", gomock.Any()).
			Return(expectedTeams, nil)

		err := performListTeams(mockOutput, mockSvc, "testorg")
		require.NoError(t, err)
	})

	t.Run("handles empty teams list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgTeams("testorg", gomock.Any()).
			Return([]*models.Team{}, nil)

		err := performListTeams(mockOutput, mockSvc, "testorg")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgTeams("testorg", gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListTeams(mockOutput, mockSvc, "testorg")
		require.Error(t, err)
	})
}

func TestPerformListTeamMembers(t *testing.T) {
	t.Run("list team members successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedMembers := []*models.User{
			{ID: 1, UserName: "user1"},
			{ID: 2, UserName: "user2"},
		}

		mockSvc.EXPECT().
			ListTeamMembers(int64(42), gomock.Any()).
			Return(expectedMembers, nil)

		err := performListTeamMembers(mockOutput, mockSvc, "testorg", "42")
		require.NoError(t, err)
	})

	t.Run("resolves team name to ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		teams := []*models.Team{defaultTeam(99, "devs")}
		mockSvc.EXPECT().
			ListOrgTeams("testorg", gomock.Any()).
			Return(teams, nil)
		mockSvc.EXPECT().
			ListTeamMembers(int64(99), gomock.Any()).
			Return([]*models.User{}, nil)

		err := performListTeamMembers(mockOutput, mockSvc, "testorg", "devs")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListTeamMembers(int64(42), gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListTeamMembers(mockOutput, mockSvc, "testorg", "42")
		require.Error(t, err)
	})
}

func TestPerformAddTeamRepo(t *testing.T) {
	t.Run("add repo to team successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			AddTeamRepo(int64(42), "owner", "repo").
			Return(nil)

		err := performAddTeamRepo(mockOutput, mockSvc, "org", "42", "owner/repo")
		require.NoError(t, err)
	})

	t.Run("resolves team name to ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		teams := []*models.Team{defaultTeam(99, "devs")}
		mockSvc.EXPECT().
			ListOrgTeams("org", gomock.Any()).
			Return(teams, nil)
		mockSvc.EXPECT().
			AddTeamRepo(int64(99), "owner", "repo").
			Return(nil)

		err := performAddTeamRepo(mockOutput, mockSvc, "org", "devs", "owner/repo")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			AddTeamRepo(int64(42), "owner", "repo").
			Return(errors.New("unauthorized"))

		err := performAddTeamRepo(mockOutput, mockSvc, "org", "42", "owner/repo")
		require.Error(t, err)
	})

	t.Run("invalid repo ref", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performAddTeamRepo(mockOutput, mockSvc, "org", "42", "invalid-repo-format")
		require.Error(t, err)
	})
}
