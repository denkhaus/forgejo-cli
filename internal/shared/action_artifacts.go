package shared

import (
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// ActionArtifactListItem is a compact action artifact for the
// `actions artifacts list` and `actions runs artifacts <run>` commands
// (plan 0001 W4). The artifact ID is what `artifacts view/download/delete`
// take directly; RunID ties an artifact back to its producing workflow run.
type ActionArtifactListItem struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	SizeInBytes        int64  `json:"size_in_bytes,omitempty"`
	Expired            bool   `json:"expired,omitempty"`
	RunID              int64  `json:"run_id,omitempty"`
	CreatedAt          string `json:"created_at,omitempty"`
	UpdatedAt          string `json:"updated_at,omitempty"`
	ExpiresAt          string `json:"expires_at,omitempty"`
	ArchiveDownloadURL string `json:"archive_download_url,omitempty"`
}

// MapActionArtifactsToListItems converts SDK action artifacts to ActionArtifactListItem slices.
func MapActionArtifactsToListItems(artifacts []*models.ActionArtifact) []ActionArtifactListItem {
	items := make([]ActionArtifactListItem, 0, len(artifacts))
	for _, a := range artifacts {
		if a == nil {
			continue
		}
		items = append(items, MapActionArtifactToListItem(a))
	}
	return items
}

// MapActionArtifactToListItem converts a single SDK action artifact to ActionArtifactListItem.
func MapActionArtifactToListItem(a *models.ActionArtifact) ActionArtifactListItem {
	if a == nil {
		return ActionArtifactListItem{}
	}
	item := ActionArtifactListItem{
		ID:                 a.ID,
		Name:               a.Name,
		SizeInBytes:        a.SizeInBytes,
		Expired:            a.Expired,
		RunID:              a.RunID,
		ArchiveDownloadURL: a.ArchiveDownloadURL,
	}
	if !a.CreatedAt.IsZero() {
		item.CreatedAt = a.CreatedAt.String()
	}
	if !a.UpdatedAt.IsZero() {
		item.UpdatedAt = a.UpdatedAt.String()
	}
	if !a.ExpiresAt.IsZero() {
		item.ExpiresAt = a.ExpiresAt.String()
	}
	return item
}
