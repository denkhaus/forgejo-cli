package shared_test

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// ResolveRunID is exercised from an external test package to avoid the
// shared <-> mocks import cycle (mocks implements shared.ForgejoService).
func TestResolveRunID(t *testing.T) {
	t.Run("returns internal id for a matching run-number", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		svc.EXPECT().ListActionRuns("o", "r", gomock.Cond(func(o forgejo_sdk.ListActionRunsOption) bool {
			return o.RunNumber == 119 // ResolveRunID must filter by run-number
		})).Return([]*models.ActionRun{{ID: 2119, Index: 119}}, nil)

		id, err := shared.ResolveRunID(svc, "o", "r", 119)
		require.NoError(t, err)
		assert.Equal(t, int64(2119), id)
	})

	t.Run("errors when no run matches the run-number", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		svc.EXPECT().ListActionRuns("o", "r", gomock.Any()).Return([]*models.ActionRun{}, nil)

		_, err := shared.ResolveRunID(svc, "o", "r", 999)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "999")
	})

	t.Run("propagates the ListActionRuns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		svc.EXPECT().ListActionRuns("o", "r", gomock.Any()).Return(nil, errors.New("boom"))

		_, err := shared.ResolveRunID(svc, "o", "r", 119)
		require.Error(t, err)
	})
}
