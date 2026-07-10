package pr

import (
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/stretchr/testify/assert"
)

func TestReviewCmd(t *testing.T) {
	cmd := ReviewCmd()
	assert.Equal(t, "review", cmd.Name)
	assert.Len(t, cmd.Commands, 5)
}

func TestParseReviewState(t *testing.T) {
	tests := []struct {
		event string
		want  forgejo_sdk.ReviewStateType
		ok    bool
	}{
		{"approve", forgejo_sdk.ReviewStateApproved, true},
		{"request-changes", forgejo_sdk.ReviewStateRequestChanges, true},
		{"comment", forgejo_sdk.ReviewStateComment, true},
		{"bogus", "", false},
	}
	for _, tt := range tests {
		got, err := parseReviewState(tt.event)
		if tt.ok {
			assert.NoError(t, err, tt.event)
			assert.Equal(t, tt.want, got, tt.event)
		} else {
			assert.Error(t, err, tt.event)
		}
	}
}
