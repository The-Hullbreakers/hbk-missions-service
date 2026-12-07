package http

import (
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// detailCredit projects a staged credit for reviewer inspection — the
// media_uri is a reference the reviewer opens via the read grant; removed
// marks media retracted while the credit was staged.
type detailCredit struct {
	ObjectiveID string `json:"objective_id"`
	UnitID      string `json:"unit_id"`
	RecipientID string `json:"recipient_id"`
	Amount      int    `json:"amount"`
	MediaURI    string `json:"media_uri,omitempty"`
	Removed     bool   `json:"removed,omitempty"`
}

// detailEvidenceMedia exposes one attached-evidence manifest entry — the
// contract's record of media actually staged onto a confirmation, readable
// by any active roster member in any contract state.
type detailEvidenceMedia struct {
	MediaURI    string `json:"media_uri"`
	ObjectiveID string `json:"objective_id"`
	UnitID      string `json:"unit_id"`
	RecipientID string `json:"recipient_id"`
}

// evidenceMediaProjection maps the attached-evidence manifest into the
// detail wire shape; nil when the contract carries no attached evidence.
func evidenceMediaProjection(entries []domain.EvidenceMedia) []detailEvidenceMedia {
	if len(entries) == 0 {
		return nil
	}
	out := make([]detailEvidenceMedia, 0, len(entries))
	for _, entry := range entries {
		out = append(out, detailEvidenceMedia{
			MediaURI:    string(entry.MediaURI),
			ObjectiveID: entry.ObjectiveID,
			UnitID:      entry.UnitID,
			RecipientID: entry.RecipientID,
		})
	}
	return out
}
