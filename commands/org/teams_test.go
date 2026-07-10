package org

import (
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestTeamsCommand(t *testing.T) {
	cmd := TeamsCmd()
	assert.Equal(t, "teams", cmd.Name)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	for _, want := range []string{"list", "members", "add-repo"} {
		assert.True(t, names[want], "missing teams subcommand %s", want)
	}
}

func TestResolveTeamID_Numeric(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockSvc := mocks.NewMockForgejoService(ctrl)

	id, err := resolveTeamID(mockSvc, "myorg", "42")
	assert.NoError(t, err)
	assert.Equal(t, int64(42), id)
}

func TestResolveTeamID_ByName(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockSvc.EXPECT().ListOrgTeams("myorg", forgejo_sdk.ListTeamsOptions{}).
		Return([]*models.Team{{ID: 7, Name: "devs"}}, nil)

	id, err := resolveTeamID(mockSvc, "myorg", "devs")
	assert.NoError(t, err)
	assert.Equal(t, int64(7), id)
}

func TestResolveTeamID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockSvc.EXPECT().ListOrgTeams("myorg", forgejo_sdk.ListTeamsOptions{}).
		Return([]*models.Team{{ID: 7, Name: "devs"}}, nil)

	_, err := resolveTeamID(mockSvc, "myorg", "missing")
	assert.Error(t, err)
}
