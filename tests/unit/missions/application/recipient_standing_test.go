package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// categoryStandingsStub returns per-bucket standings keyed by category.
type categoryStandingsStub struct {
	byCategory map[string][]domain.Standing
	calls      []string
	err        error
}

func (s *categoryStandingsStub) ListStandings(_, category string, _ domain.Track, _ int) ([]domain.Standing, error) {
	s.calls = append(s.calls, category)
	return s.byCategory[category], s.err
}

func recipientCreditsMother() []domain.MeritCredit {
	return []domain.MeritCredit{
		{SeasonID: "season-1", Category: "PVP_AIR", Track: domain.TrackIndividual, RecipientID: "mira", Amount: 120, ContractID: "c1", ObjectiveID: "o1"},
		{SeasonID: "season-1", Category: "RACING", Track: domain.TrackIndividual, RecipientID: "mira", Amount: 80, ContractID: "c1", ObjectiveID: "o2"},
		{SeasonID: "season-1", Category: "PVP_AIR", Track: domain.TrackIndividual, RecipientID: "kai", Amount: 190, ContractID: "c2", ObjectiveID: "o1"},
	}
}

func TestRecipientStanding_ReturnsOverallAndCategoryRanks(t *testing.T) {
	// Arrange: kai trails mira overall but leads PVP_AIR; RACING is never
	// queried because kai has no credits there.
	credits := &overallCreditsStub{credits: recipientCreditsMother(), completed: map[string]bool{"c1": true, "c2": true}}
	buckets := &categoryStandingsStub{byCategory: map[string][]domain.Standing{
		"PVP_AIR": {
			{SeasonID: "season-1", Category: "PVP_AIR", Track: domain.TrackIndividual, RecipientID: "kai", Total: 190},
			{SeasonID: "season-1", Category: "PVP_AIR", Track: domain.TrackIndividual, RecipientID: "mira", Total: 120},
		},
	}}
	handler := application.NewGetRecipientStandingHandler(
		&fakeLeaderboardSeasonReader{season: domain.NewSeason("season-1", domain.SeasonStateActive)},
		credits, buckets)

	// Act
	got, err := handler.Handle("season-1", "kai")

	// Assert
	require.NoError(t, err)
	require.Equal(t, "season-1", got.SeasonID)
	require.Equal(t, "kai", got.Overall.RecipientID)
	require.Equal(t, 2, got.Overall.Rank)
	require.Equal(t, 190, got.Overall.Total)
	require.Len(t, got.Categories, 1)
	require.Equal(t, "PVP_AIR", got.Categories[0].Category)
	require.Equal(t, 1, got.Categories[0].Entry.Rank)
	require.Equal(t, 190, got.Categories[0].Entry.Total)
	require.Equal(t, []string{"PVP_AIR"}, buckets.calls)
}

func TestRecipientStanding_AbsentRecipientReturnsStandingNotFound(t *testing.T) {
	// Arrange: credits exist, but none for player-9.
	credits := &overallCreditsStub{credits: recipientCreditsMother(), completed: map[string]bool{"c1": true, "c2": true}}
	buckets := &categoryStandingsStub{}
	handler := application.NewGetRecipientStandingHandler(
		&fakeLeaderboardSeasonReader{season: domain.NewSeason("season-1", domain.SeasonStateActive)},
		credits, buckets)

	// Act
	_, err := handler.Handle("season-1", "player-9")

	// Assert
	require.ErrorIs(t, err, domain.ErrStandingNotFound)
	require.Empty(t, buckets.calls)
}

func TestRecipientStanding_UnknownSeasonPropagates(t *testing.T) {
	// Arrange
	credits := &overallCreditsStub{}
	handler := application.NewGetRecipientStandingHandler(
		&fakeLeaderboardSeasonReader{err: domain.ErrSeasonNotFound},
		credits, &categoryStandingsStub{})

	// Act
	_, err := handler.Handle("season-x", "kai")

	// Assert
	require.ErrorIs(t, err, domain.ErrSeasonNotFound)
	require.Equal(t, 0, credits.calls)
}

func TestRecipientStanding_PropagatesCreditsReadFailure(t *testing.T) {
	// Arrange
	want := errors.New("credits store unavailable")
	credits := &overallCreditsStub{err: want}
	handler := application.NewGetRecipientStandingHandler(
		&fakeLeaderboardSeasonReader{season: domain.NewSeason("season-1", domain.SeasonStateActive)},
		credits, &categoryStandingsStub{})

	// Act
	_, err := handler.Handle("season-1", "kai")

	// Assert
	require.ErrorIs(t, err, want)
}
