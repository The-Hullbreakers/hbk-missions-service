package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

func rankedIdentity(t *testing.T, playerID string) domain.CallerIdentity {
	t.Helper()
	identity, err := domain.NewCallerIdentity(playerID, nil, nil)
	require.NoError(t, err)
	return identity
}

func TestRankedMessages_FreshMemberSeesOnlyIntro(t *testing.T) {
	// Arrange — no published recap, intro still pending.
	reader := &rankedReaderStub{latestSeason: "", acked: map[string]bool{}}
	handler := application.NewGetRankedMessagesHandler(reader)

	// Act
	got, err := handler.Handle(context.Background(), rankedIdentity(t, "player-1"))

	// Assert
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, application.RankedIntroID, got[0].ID)
	assert.Equal(t, "intro", got[0].Kind)
	assert.Nil(t, got[0].Placement)
}

func TestRankedMessages_NothingPendingReturnsEmptySlice(t *testing.T) {
	// Arrange — no recap and the intro was already acknowledged.
	reader := &rankedReaderStub{
		latestSeason: "",
		acked:        map[string]bool{"player-1\x00" + application.RankedIntroID: true},
	}
	handler := application.NewGetRankedMessagesHandler(reader)

	// Act
	got, err := handler.Handle(context.Background(), rankedIdentity(t, "player-1"))

	// Assert
	require.NoError(t, err)
	require.NotNil(t, got, "empty result must be a non-nil slice for JSON []")
	assert.Empty(t, got)
}

func TestRankedMessages_RankedMemberSeesRecapThenIntro(t *testing.T) {
	// Arrange — latest published recap holds the caller's placement.
	placement := &application.SeasonRecapPlacement{Rank: 3, Merits: 120, Participants: 48}
	reader := &rankedReaderStub{
		latestSeason: "season-1",
		placements:   map[string]map[string]*application.SeasonRecapPlacement{"season-1": {"player-1": placement}},
		acked:        map[string]bool{},
	}
	handler := application.NewGetRankedMessagesHandler(reader)

	// Act
	got, err := handler.Handle(context.Background(), rankedIdentity(t, "player-1"))

	// Assert
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "season-recap:season-1", got[0].ID)
	assert.Equal(t, "season_recap", got[0].Kind)
	assert.Equal(t, "season-1", got[0].SeasonID)
	require.NotNil(t, got[0].Placement)
	assert.Equal(t, 3, got[0].Placement.Rank)
	assert.Equal(t, 120, got[0].Placement.Merits)
	assert.Equal(t, 48, got[0].Placement.Participants)
	assert.Equal(t, application.RankedIntroID, got[1].ID)
	assert.Equal(t, "intro", got[1].Kind)
}

func TestRankedMessages_AckedRecapHiddenIntroRemains(t *testing.T) {
	// Arrange — placement exists but its message was acknowledged.
	placement := &application.SeasonRecapPlacement{Rank: 1, Merits: 300, Participants: 10}
	reader := &rankedReaderStub{
		latestSeason: "season-1",
		placements:   map[string]map[string]*application.SeasonRecapPlacement{"season-1": {"player-1": placement}},
		acked: map[string]bool{
			"player-1\x00season-recap:season-1": true,
		},
	}
	handler := application.NewGetRankedMessagesHandler(reader)

	// Act
	got, err := handler.Handle(context.Background(), rankedIdentity(t, "player-1"))

	// Assert
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, application.RankedIntroID, got[0].ID)
}

func TestRankedMessages_UnrankedInLatestRecapShowsNoRecap(t *testing.T) {
	// Arrange — latest recap published but the caller holds no placement;
	// an older recap placement must NOT be used as fallback.
	reader := &rankedReaderStub{
		latestSeason: "season-2",
		placements: map[string]map[string]*application.SeasonRecapPlacement{
			"season-1": {"player-1": {Rank: 2, Merits: 90, Participants: 20}},
		},
		acked: map[string]bool{},
	}
	handler := application.NewGetRankedMessagesHandler(reader)

	// Act
	got, err := handler.Handle(context.Background(), rankedIdentity(t, "player-1"))

	// Assert
	require.NoError(t, err)
	require.Len(t, got, 1, "no recap fallback to the older season")
	assert.Equal(t, application.RankedIntroID, got[0].ID)
	assert.NotContains(t, reader.calls, "placement:season-1:player-1",
		"the handler must only consult the latest recap season")
}

func TestRankedMessages_PlayerPartitionIsolation(t *testing.T) {
	// Arrange — one shared reader; only player-1 holds a placement.
	reader := &rankedReaderStub{
		latestSeason: "season-1",
		placements: map[string]map[string]*application.SeasonRecapPlacement{
			"season-1": {"player-1": {Rank: 4, Merits: 55, Participants: 30}},
		},
		acked: map[string]bool{},
	}
	handler := application.NewGetRankedMessagesHandler(reader)

	// Act
	got1, err1 := handler.Handle(context.Background(), rankedIdentity(t, "player-1"))
	got2, err2 := handler.Handle(context.Background(), rankedIdentity(t, "player-2"))

	// Assert
	require.NoError(t, err1)
	require.NoError(t, err2)
	require.Len(t, got1, 2, "player-1 sees recap + intro")
	require.Len(t, got2, 1, "player-2 sees only intro")
	assert.Equal(t, application.RankedIntroID, got2[0].ID)
	assert.Contains(t, reader.calls, "placement:season-1:player-1")
	assert.Contains(t, reader.calls, "placement:season-1:player-2")
}

func TestRankedMessages_PropagatesReaderErrors(t *testing.T) {
	// Arrange
	want := errors.New("store unavailable")
	reader := &rankedReaderStub{latestErr: want}
	handler := application.NewGetRankedMessagesHandler(reader)

	// Act
	_, err := handler.Handle(context.Background(), rankedIdentity(t, "player-1"))

	// Assert
	require.ErrorIs(t, err, want, "storage errors must not be swallowed")
}
