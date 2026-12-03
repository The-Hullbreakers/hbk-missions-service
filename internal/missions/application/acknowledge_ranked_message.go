package application

import (
	"context"
	"strings"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// AcknowledgeRankedMessageHandler records the authenticated caller's
// acknowledgement for an eligible ranked message. Eligibility is the
// constant intro, or a season-recap ID whose published recap still holds
// the caller's own placement — including older published recaps.
type AcknowledgeRankedMessageHandler struct {
	reader RankedMessageReader
	writer RankedMessageWriter
}

// NewAcknowledgeRankedMessageHandler creates the handler with its ports.
func NewAcknowledgeRankedMessageHandler(reader RankedMessageReader, writer RankedMessageWriter) *AcknowledgeRankedMessageHandler {
	return &AcknowledgeRankedMessageHandler{reader: reader, writer: writer}
}

// Handle validates eligibility and writes the receipt for the caller.
// Ineligible, oversized, or malformed IDs return
// domain.ErrRankedMessageNotFound and never reach the writer.
func (h *AcknowledgeRankedMessageHandler) Handle(ctx context.Context, identity domain.CallerIdentity, messageID string) error {
	playerID := identity.PlayerID()
	if len(messageID) > maxRankedMessageIDLength {
		return domain.ErrRankedMessageNotFound
	}
	switch {
	case messageID == RankedIntroID:
		return h.writer.Acknowledge(ctx, playerID, messageID)
	case strings.HasPrefix(messageID, seasonRecapMessagePrefix):
		seasonID := strings.TrimPrefix(messageID, seasonRecapMessagePrefix)
		if seasonID == "" {
			return domain.ErrRankedMessageNotFound
		}
		placement, err := h.reader.PublishedRecapPlacement(ctx, seasonID, playerID)
		if err != nil {
			return err
		}
		if placement == nil {
			return domain.ErrRankedMessageNotFound
		}
		return h.writer.Acknowledge(ctx, playerID, messageID)
	default:
		return domain.ErrRankedMessageNotFound
	}
}
