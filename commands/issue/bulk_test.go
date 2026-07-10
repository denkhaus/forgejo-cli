package issue

import (
	"context"
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
	"go.uber.org/mock/gomock"
)

func TestParseIssueIndices(t *testing.T) {
	t.Run("parses positional args", func(t *testing.T) {
		app := &cli.Command{
			Action: func(_ context.Context, cmd *cli.Command) error {
				indices, err := parseIssueIndices(cmd)
				assert.NoError(t, err)
				assert.Equal(t, []int64{1, 22, 333}, indices)
				return nil
			},
		}
		err := app.Run(context.Background(), []string{"bulk", "1", "22", "333"})
		assert.NoError(t, err)
	})

	t.Run("errors when none provided", func(t *testing.T) {
		app := &cli.Command{
			Action: func(_ context.Context, cmd *cli.Command) error {
				_, err := parseIssueIndices(cmd)
				assert.Error(t, err)
				return nil
			},
		}
		err := app.Run(context.Background(), []string{"bulk"})
		assert.NoError(t, err)
	})
}

func TestBulkResult(t *testing.T) {
	t.Run("includes errors when present", func(t *testing.T) {
		r := bulkResult("close", 2, 3, false, []error{errors.New("boom")})
		assert.Equal(t, "close", r["action"])
		assert.Equal(t, 2, r["affected"])
		assert.Equal(t, 3, r["total"])
		assert.Equal(t, false, r["dry_run"])
		assert.Contains(t, r["errors"], "boom")
	})

	t.Run("omits errors when absent", func(t *testing.T) {
		r := bulkResult("label", 3, 3, true, nil)
		_, hasErrs := r["errors"]
		assert.False(t, hasErrs)
		assert.Equal(t, true, r["dry_run"])
	})
}

func TestResolveLabelIDs(t *testing.T) {
	t.Run("numeric and named mixed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		svc := mocks.NewMockForgejoService(ctrl)
		svc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return([]*models.Label{
				{ID: 9, Name: "bug"},
			}, nil)

		ids, err := resolveLabelIDs(svc, "owner", "repo", "5,bug")
		assert.NoError(t, err)
		assert.Equal(t, []int64{5, 9}, ids)
	})
}
