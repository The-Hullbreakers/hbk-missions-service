package dynamodb

import (
	"strconv"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// pendingCreditsToAttribute serializes staged credits as a list of maps so the
// contract item carries the full adjudication context — including the removed
// flag on retracted evidence media.
func pendingCreditsToAttribute(credits []domain.MeritCredit) types.AttributeValue {
	items := make([]types.AttributeValue, 0, len(credits))
	for _, c := range credits {
		m := map[string]types.AttributeValue{
			"ConfirmationID": &types.AttributeValueMemberS{Value: c.ConfirmationID},
			"ObjectiveID":    &types.AttributeValueMemberS{Value: c.ObjectiveID},
			"UnitID":         &types.AttributeValueMemberS{Value: c.UnitID},
			"RecipientID":    &types.AttributeValueMemberS{Value: c.RecipientID},
			"SeasonID":       &types.AttributeValueMemberS{Value: c.SeasonID},
			"Category":       &types.AttributeValueMemberS{Value: c.Category},
			"Track":          &types.AttributeValueMemberS{Value: string(c.Track)},
			"ContractID":     &types.AttributeValueMemberS{Value: c.ContractID},
			"Amount":         &types.AttributeValueMemberN{Value: strconv.Itoa(c.Amount)},
		}
		if c.MediaURI != "" {
			m["MediaURI"] = &types.AttributeValueMemberS{Value: string(c.MediaURI)}
		}
		if c.Removed {
			m["Removed"] = &types.AttributeValueMemberBOOL{Value: true}
		}
		items = append(items, &types.AttributeValueMemberM{Value: m})
	}
	return &types.AttributeValueMemberL{Value: items}
}

// pendingCreditsFromItem restores staged credits from a persisted contract item.
func pendingCreditsFromItem(item map[string]types.AttributeValue) []domain.MeritCredit {
	list, ok := item["PendingCredits"].(*types.AttributeValueMemberL)
	if !ok || len(list.Value) == 0 {
		return nil
	}
	credits := make([]domain.MeritCredit, 0, len(list.Value))
	for _, v := range list.Value {
		m, ok := v.(*types.AttributeValueMemberM)
		if !ok {
			continue
		}
		credits = append(credits, domain.MeritCredit{
			ConfirmationID: getString(m.Value, "ConfirmationID"),
			ObjectiveID:    getString(m.Value, "ObjectiveID"),
			UnitID:         getString(m.Value, "UnitID"),
			RecipientID:    getString(m.Value, "RecipientID"),
			SeasonID:       getString(m.Value, "SeasonID"),
			Category:       getString(m.Value, "Category"),
			Track:          domain.Track(getString(m.Value, "Track")),
			ContractID:     getString(m.Value, "ContractID"),
			Amount:         getInt(m.Value, "Amount"),
			MediaURI:       domain.MediaURI(getString(m.Value, "MediaURI")),
			Removed:        getBool(m.Value, "Removed"),
		})
	}
	return credits
}
