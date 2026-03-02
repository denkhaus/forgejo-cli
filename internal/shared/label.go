// Package shared provides common utilities for forgejo-cli commands.
package shared

import (
	"fmt"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
)

// ResolveLabelName resolves a label name to its ID.
func ResolveLabelName(owner, repo, name string, svc forgejo.ForgejoService) (int64, error) {
	labels, err := svc.ListRepoLabels(owner, repo, forgejo_sdk.ListLabelsOptions{})
	if err != nil {
		return 0, err
	}
	for _, label := range labels {
		if strings.EqualFold(label.Name, name) {
			return label.ID, nil
		}
	}
	return 0, fmt.Errorf("label '%s' not found", name)
}
