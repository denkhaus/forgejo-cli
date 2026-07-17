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

func TestPerformListOrgSecrets(t *testing.T) {
	t.Run("list secrets successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgActionSecrets("testorg", gomock.Any()).
			Return([]*models.Secret{}, nil)

		err := performListOrgSecrets(mockOutput, mockSvc, "testorg")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgActionSecrets("testorg", gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListOrgSecrets(mockOutput, mockSvc, "testorg")
		require.Error(t, err)
	})
}

func TestPerformSetOrgSecret(t *testing.T) {
	t.Run("set secret successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateOrgActionSecret("testorg", gomock.Any()).
			DoAndReturn(func(_ string, opts forgejo_sdk.CreateSecretOption) error {
				require.Equal(t, "secret-name", opts.Name)
				require.Equal(t, "secret-value", opts.Data)
				return nil
			})

		err := performSetOrgSecret(mockOutput, mockSvc, "testorg", "secret-name", "secret-value")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateOrgActionSecret("testorg", gomock.Any()).
			Return(errors.New("unauthorized"))

		err := performSetOrgSecret(mockOutput, mockSvc, "testorg", "secret-name", "secret-value")
		require.Error(t, err)
	})
}

func TestPerformDeleteOrgSecret(t *testing.T) {
	t.Run("delete secret successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteOrgActionSecret("testorg", "secret-name").
			Return(nil)

		err := performDeleteOrgSecret(mockOutput, mockSvc, "testorg", "secret-name")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteOrgActionSecret("testorg", "secret-name").
			Return(errors.New("not found"))

		err := performDeleteOrgSecret(mockOutput, mockSvc, "testorg", "secret-name")
		require.Error(t, err)
	})
}

func TestPerformListOrgVariables(t *testing.T) {
	t.Run("list variables successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgActionVariables("testorg", gomock.Any()).
			Return([]*models.ActionVariable{}, nil)

		err := performListOrgVariables(mockOutput, mockSvc, "testorg")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgActionVariables("testorg", gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListOrgVariables(mockOutput, mockSvc, "testorg")
		require.Error(t, err)
	})
}

func TestPerformGetOrgVariable(t *testing.T) {
	t.Run("get variable successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		variable := &models.ActionVariable{Name: "var1"}
		mockSvc.EXPECT().
			GetOrgActionVariable("testorg", "var1").
			Return(variable, nil)

		err := performGetOrgVariable(mockOutput, mockSvc, "testorg", "var1")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetOrgActionVariable("testorg", "var1").
			Return(nil, errors.New("not found"))

		err := performGetOrgVariable(mockOutput, mockSvc, "testorg", "var1")
		require.Error(t, err)
	})
}

func TestPerformSetOrgVariable(t *testing.T) {
	t.Run("set variable successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateOrgActionVariable("testorg", "var1", gomock.Any()).
			DoAndReturn(func(_, _ string, opts models.CreateVariableOption) error {
				require.NotNil(t, opts.Value)
				require.Equal(t, "value1", *opts.Value)
				return nil
			})

		err := performSetOrgVariable(mockOutput, mockSvc, "testorg", "var1", "value1")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateOrgActionVariable("testorg", "var1", gomock.Any()).
			Return(errors.New("forbidden"))

		err := performSetOrgVariable(mockOutput, mockSvc, "testorg", "var1", "value1")
		require.Error(t, err)
	})
}

func TestPerformDeleteOrgVariable(t *testing.T) {
	t.Run("delete variable successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteOrgActionVariable("testorg", "var1").
			Return(nil)

		err := performDeleteOrgVariable(mockOutput, mockSvc, "testorg", "var1")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteOrgActionVariable("testorg", "var1").
			Return(errors.New("not found"))

		err := performDeleteOrgVariable(mockOutput, mockSvc, "testorg", "var1")
		require.Error(t, err)
	})
}

func TestPerformSearchOrgRunnerJobs(t *testing.T) {
	t.Run("search jobs successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			SearchOrgRunnerJobs("testorg", gomock.Any()).
			DoAndReturn(func(_ string, opts forgejo_sdk.SearchOrgRunnerJobsOption) ([]*models.ActionRunJob, error) {
				require.Equal(t, []string{"linux", "amd64"}, opts.Labels)
				return []*models.ActionRunJob{}, nil
			})

		err := performSearchOrgRunnerJobs(mockOutput, mockSvc, "testorg", []string{"linux", "amd64"})
		require.NoError(t, err)
	})

	t.Run("search with empty labels", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			SearchOrgRunnerJobs("testorg", gomock.Any()).
			DoAndReturn(func(_ string, opts forgejo_sdk.SearchOrgRunnerJobsOption) ([]*models.ActionRunJob, error) {
				require.Empty(t, opts.Labels)
				return []*models.ActionRunJob{}, nil
			})

		err := performSearchOrgRunnerJobs(mockOutput, mockSvc, "testorg", []string{})
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			SearchOrgRunnerJobs("testorg", gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performSearchOrgRunnerJobs(mockOutput, mockSvc, "testorg", []string{"linux"})
		require.Error(t, err)
	})
}

func TestPerformListOrgRunners(t *testing.T) {
	t.Run("list runners successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintActionRunners(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgRunners("testorg", gomock.Any()).
			DoAndReturn(func(_ string, opts forgejo_sdk.ListActionRunnersOption) ([]*models.ActionRunner, error) {
				require.Equal(t, 1, opts.Page)
				require.Equal(t, 10, opts.PageSize)
				return []*models.ActionRunner{}, nil
			})

		err := performListOrgRunners(mockOutput, mockSvc, "testorg", false, 1, 10)
		require.NoError(t, err)
	})

	t.Run("list all runners with pagination", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintActionRunners(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgRunners("testorg", gomock.Any()).
			Return([]*models.ActionRunner{}, nil).
			AnyTimes()

		err := performListOrgRunners(mockOutput, mockSvc, "testorg", true, 1, 10)
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListOrgRunners("testorg", gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListOrgRunners(mockOutput, mockSvc, "testorg", false, 1, 10)
		require.Error(t, err)
	})
}

func TestPerformViewOrgRunner(t *testing.T) {
	t.Run("view runner successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintActionRunnerView(gomock.Any()).Return(nil)

		runner := &models.ActionRunner{ID: 123}
		mockSvc.EXPECT().
			GetOrgRunner("testorg", int64(123)).
			Return(runner, nil)

		err := performViewOrgRunner(mockOutput, mockSvc, "testorg", 123)
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetOrgRunner("testorg", int64(123)).
			Return(nil, errors.New("not found"))

		err := performViewOrgRunner(mockOutput, mockSvc, "testorg", 123)
		require.Error(t, err)
	})
}

func TestPerformDeleteOrgRunner(t *testing.T) {
	t.Run("delete runner successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteOrgRunner("testorg", int64(123)).
			Return(nil)

		err := performDeleteOrgRunner(mockOutput, mockSvc, "testorg", 123)
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteOrgRunner("testorg", int64(123)).
			Return(errors.New("unauthorized"))

		err := performDeleteOrgRunner(mockOutput, mockSvc, "testorg", 123)
		require.Error(t, err)
	})
}

func TestPerformGetOrgRunnerRegistrationToken(t *testing.T) {
	t.Run("get token successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintRegistrationToken(gomock.Any()).Return(nil)

		token := &models.RegistrationToken{}
		mockSvc.EXPECT().
			GetOrgRunnerRegistrationToken("testorg").
			Return(token, nil)

		err := performGetOrgRunnerRegistrationToken(mockOutput, mockSvc, "testorg")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetOrgRunnerRegistrationToken("testorg").
			Return(nil, errors.New("forbidden"))

		err := performGetOrgRunnerRegistrationToken(mockOutput, mockSvc, "testorg")
		require.Error(t, err)
	})
}
