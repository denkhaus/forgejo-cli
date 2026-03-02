// Package forgejo provides dependency tracking functionality.
package forgejo

import (
	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
)

// Dependencies holds issue dependency information.
type Dependencies struct {
	BlockedBy []int64 `json:"blocked_by"`
	Blocking  []int64 `json:"blocking"`
}

// GetDependencies returns issue dependencies (both blocked by and blocking).
func (s *forgejoImpl) GetDependencies(owner, repo string, index int64) (*Dependencies, error) {
	blockedBy, err := s.ListIssueDependencies(owner, repo, index, forgejo_sdk.ListDependenciesOptions{})
	if err != nil {
		return nil, err
	}

	blocking, err := s.ListIssueBlockedBy(owner, repo, index)
	if err != nil {
		return nil, err
	}

	var blockedByIDs, blockingIDs []int64
	for _, dep := range blockedBy {
		blockedByIDs = append(blockedByIDs, dep.ID)
	}
	for _, dep := range blocking {
		blockingIDs = append(blockingIDs, dep.ID)
	}

	return &Dependencies{
		BlockedBy: blockedByIDs,
		Blocking:  blockingIDs,
	}, nil
}
