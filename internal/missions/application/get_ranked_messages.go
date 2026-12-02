package application

import (
	"context"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// GetRankedMessagesHandler returns the caller's pending ranked messages:
// at most one season_recap entry for the latest published official recap
// holding the caller's own unacknowledged placement, followed by the
// unacknowledged intro. It never falls back to an older recap and never
// consults live standings.
type GetRankedMessagesHandler struct {
	reader RankedMessageReader
}

// NewGetRankedMessagesHandler creates the handler with its read port.
func NewGetRankedMessagesHandler(reader RankedMessageReader) *GetRankedMessagesHandler {
	return &GetRankedMessagesHandler{reader: reader}
}

// Handle composes the pending messages for the authenticated caller.
func (h *GetRankedMessagesHandler) Handle(ctx context.Context, identity domain.CallerIdentity) ([]RankedMessage, error) {
	messages := []RankedMessage{}
	playerID := identity.PlayerID()

	seasonID, err := h.reader.LatestRecapSeason(ctx)
	if err != nil {
		return nil, err
	}
	if seasonID != "" {
		placement, err := h.reader.PublishedRecapPlacement(ctx, seasonID, playerID)
		if err != nil {
			return nil, err
		}
		if placement != nil {
			messageID := seasonRecapMessageID(seasonID)
			acked, err := h.reader.Acknowledged(ctx, playerID, messageID)
			if err != nil {
				return nil, err
			}
			if !acked {
				messages = append(messages, RankedMessage{
					ID:        messageID,
					Kind:      rankedMessageKindRecap,
					SeasonID:  seasonID,
					Placement: placement,
				})
			}
		}
	}

	introAcked, err := h.reader.Acknowledged(ctx, playerID, RankedIntroID)
	if err != nil {
		return nil, err
	}
	if !introAcked {
		messages = append(messages, RankedMessage{ID: RankedIntroID, Kind: rankedMessageKindIntro})
	}
	return messages, nil
}
