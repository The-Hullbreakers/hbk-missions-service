package dynamodb

import (
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// evidenceMediaToAttribute serializes the attached-evidence manifest as a
// list of maps — the same shape family as PendingCredits — so the contract
// item keeps media attachment as durable evidence history.
func evidenceMediaToAttribute(entries []domain.EvidenceMedia) types.AttributeValue {
	items := make([]types.AttributeValue, 0, len(entries))
	for _, e := range entries {
		items = append(items, &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
			"MediaURI":    &types.AttributeValueMemberS{Value: string(e.MediaURI)},
			"ObjectiveID": &types.AttributeValueMemberS{Value: e.ObjectiveID},
			"UnitID":      &types.AttributeValueMemberS{Value: e.UnitID},
			"RecipientID": &types.AttributeValueMemberS{Value: e.RecipientID},
		}})
	}
	return &types.AttributeValueMemberL{Value: items}
}

// evidenceMediaFromItem restores the persisted manifest entries.
func evidenceMediaFromItem(item map[string]types.AttributeValue) []domain.EvidenceMedia {
	list, ok := item["EvidenceMedia"].(*types.AttributeValueMemberL)
	if !ok || len(list.Value) == 0 {
		return nil
	}
	entries := make([]domain.EvidenceMedia, 0, len(list.Value))
	for _, v := range list.Value {
		m, ok := v.(*types.AttributeValueMemberM)
		if !ok {
			continue
		}
		entries = append(entries, domain.EvidenceMedia{
			MediaURI:    domain.MediaURI(getString(m.Value, "MediaURI")),
			ObjectiveID: getString(m.Value, "ObjectiveID"),
			UnitID:      getString(m.Value, "UnitID"),
			RecipientID: getString(m.Value, "RecipientID"),
		})
	}
	return entries
}
