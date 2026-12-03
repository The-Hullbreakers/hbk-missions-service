package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

func TestRankedMessages_AcknowledgeIntroWritesReceipt(t *testing.T) {
	// Arrange
	reader := &rankedReaderStub{}
	writer := &rankedWriterStub{}
	handler := application.NewAcknowledgeRankedMessageHandler(reader, writer)
	identity := rankedIdentity(t, "player-1")

	// Act
	err := handler.Handle(context.Background(), identity, application.RankedIntroID)

	// Assert
	require.NoError(t, err)
	require.Equal(t, []string{"ack:player-1:" + application.RankedIntroID}, writer.calls)
}

func TestRankedMessages_AcknowledgeRecapWithOwnPlacement(t *testing.T) {
	// Arrange — published recap holds the caller's placement.
	reader := &rankedReaderStub{
		placements: map[string]map[string]*application.SeasonRecapPlacement{
			"season-1": {"player-1": {Rank: 3, Merits: 120, Participants: 48}},
		},
	}
	writer := &rankedWriterStub{}
	handler := application.NewAcknowledgeRankedMessageHandler(reader, writer)

	// Act
	err := handler.Handle(context.Background(), rankedIdentity(t, "player-1"), "season-recap:season-1")

	// Assert
	require.NoError(t, err)
	require.Equal(t, []string{"ack:player-1:season-recap:season-1"}, writer.calls)
}

func TestRankedMessages_AcknowledgeRepeatIsIdempotent(t *testing.T) {
	// Arrange — repeat acknowledgement of an eligible message.
	reader := &rankedReaderStub{}
	writer := &rankedWriterStub{}
	handler := application.NewAcknowledgeRankedMessageHandler(reader, writer)
	identity := rankedIdentity(t, "player-1")

	// Act
	require.NoError(t, handler.Handle(context.Background(), identity, application.RankedIntroID))
	require.NoError(t, handler.Handle(context.Background(), identity, application.RankedIntroID))

	// Assert — the writer port treats ConditionalCheckFailed as success,
	// so a repeat ack still resolves without error.
	require.Len(t, writer.calls, 2)
}

func TestRankedMessages_AcknowledgeOlderRecapAfterSuccessor(t *testing.T) {
	// Arrange — a newer recap exists (latest=season-2) but the older
	// published recap still holds the caller's placement.
	reader := &rankedReaderStub{
		latestSeason: "season-2",
		placements: map[string]map[string]*application.SeasonRecapPlacement{
			"season-1": {"player-1": {Rank: 5, Merits: 40, Participants: 12}},
		},
	}
	writer := &rankedWriterStub{}
	handler := application.NewAcknowledgeRankedMessageHandler(reader, writer)

	// Act
	err := handler.Handle(context.Background(), rankedIdentity(t, "player-1"), "season-recap:season-1")

	// Assert
	require.NoError(t, err, "older published recaps remain acknowledgeable")
	require.Equal(t, []string{"ack:player-1:season-recap:season-1"}, writer.calls)
}

func TestRankedMessages_AcknowledgeUnknownAndForeignIDsRejected(t *testing.T) {
	// Arrange — table of ineligible IDs; no writer call may occur.
	cases := map[string]*rankedReaderStub{
		"malformed":                   {},
		"season-recap:":               {},
		"season-recap:unknown-season": {placements: map[string]map[string]*application.SeasonRecapPlacement{}},
		"season-recap:season-1":       {placements: map[string]map[string]*application.SeasonRecapPlacement{"season-1": {"player-2": {Rank: 1, Merits: 9, Participants: 2}}}},
	}
	for messageID, reader := range cases {
		t.Run(messageID, func(t *testing.T) {
			writer := &rankedWriterStub{}
			handler := application.NewAcknowledgeRankedMessageHandler(reader, writer)

			err := handler.Handle(context.Background(), rankedIdentity(t, "player-1"), messageID)

			require.ErrorIs(t, err, domain.ErrRankedMessageNotFound)
			assert.Empty(t, writer.calls, "ineligible IDs must not write receipts")
		})
	}
}

func TestRankedMessages_AcknowledgeOversizedIDRejected(t *testing.T) {
	// Arrange — an ID beyond the bound must not reach the writer or reader.
	reader := &rankedReaderStub{}
	writer := &rankedWriterStub{}
	handler := application.NewAcknowledgeRankedMessageHandler(reader, writer)
	oversized := "season-recap:" + strings.Repeat("s", 300)

	// Act
	err := handler.Handle(context.Background(), rankedIdentity(t, "player-1"), oversized)

	// Assert
	require.ErrorIs(t, err, domain.ErrRankedMessageNotFound)
	assert.Empty(t, writer.calls)
}

func TestRankedMessages_AcknowledgePropagatesWriterError(t *testing.T) {
	// Arrange
	want := errors.New("write failed")
	reader := &rankedReaderStub{}
	writer := &rankedWriterStub{err: want}
	handler := application.NewAcknowledgeRankedMessageHandler(reader, writer)

	// Act
	err := handler.Handle(context.Background(), rankedIdentity(t, "player-1"), application.RankedIntroID)

	// Assert
	require.ErrorIs(t, err, want)
}
