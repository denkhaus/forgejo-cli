// Package forgejo provides dependency tracking functionality.
package forgejo

import (
	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/shared"
)

// GetDependencies returns issue dependencies (both blocked by and blocking).
func (s *forgejoImpl) GetDependencies(owner, repo string, index int64) (*shared.Dependencies, error) {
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
		blockedByIDs = append(blockedByIDs, dep.Index) // Use issue number, not database ID
	}
	for _, dep := range blocking {
		blockingIDs = append(blockingIDs, dep.Index) // Use issue number, not database ID
	}

	return &shared.Dependencies{
		BlockedBy: blockedByIDs,
		Blocking:  blockingIDs,
	}, nil
}

// ClearIssueDependencies removes all dependencies that the given issue depends on
// (i.e. clears its "blocked by" list). It lists the current dependencies and
// removes each one by issue number.
func (s *forgejoImpl) ClearIssueDependencies(owner, repo string, index int64) error {
	deps, _, err := s.client.ListIssueDependencies(owner, repo, index, forgejo_sdk.ListDependenciesOptions{})
	if err != nil {
		return err
	}
	for _, dep := range deps {
		if _, err := s.client.RemoveIssueDependency(owner, repo, index, dep.Index); err != nil {
			return err
		}
	}
	return nil
}
