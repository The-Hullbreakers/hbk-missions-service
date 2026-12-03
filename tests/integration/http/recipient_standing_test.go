package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missionhttp "github.com/hbk/hbk-missions-service/internal/missions/interface/http"
)

// recipientCreditsDouble is an OverallCreditsReader stub.
type recipientCreditsDouble struct {
	credits   []domain.MeritCredit
	completed map[string]bool
}

func (r *recipientCreditsDouble) ListOverallCredits(string) ([]domain.MeritCredit, map[string]bool, error) {
	return r.credits, r.completed, nil
}

// recipientBucketsDouble is a LeaderboardReader stub keyed by category.
type recipientBucketsDouble struct {
	byCategory map[string][]domain.Standing
}

func (r *recipientBucketsDouble) ListStandings(_, category string, _ domain.Track, _ int) ([]domain.Standing, error) {
	return r.byCategory[category], nil
}

// recipientSeasonsDouble resolves only the seeded season id.
type recipientSeasonsDouble struct {
	season domain.Season
}

func (r *recipientSeasonsDouble) Get(seasonID string) (domain.Season, error) {
	if r.season.SeasonID != seasonID {
		return domain.Season{}, domain.ErrSeasonNotFound
	}
	return r.season, nil
}

// recipientStandingServer mirrors the composition wiring for the route.
func recipientStandingServer(session boundarySession, handler *application.GetRecipientStandingHandler) *httptest.Server {
	auth := missionhttp.NewAuthMiddleware(session)
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/missions/seasons/{season_id}/standings/recipients/{recipient_id}",
		auth.Authenticate(missionhttp.RecipientStandingHandler(handler)))
	return httptest.NewServer(mux)
}

// recipientMother seeds mira (200 across two categories) and kai (190 PVP_AIR).
func recipientMother() *httptest.Server {
	credits := []domain.MeritCredit{
		{SeasonID: "season-1", Category: "PVP_AIR", Track: domain.TrackIndividual, RecipientID: "mira", Amount: 120, ContractID: "c1", ObjectiveID: "o1"},
		{SeasonID: "season-1", Category: "RACING", Track: domain.TrackIndividual, RecipientID: "mira", Amount: 80, ContractID: "c1", ObjectiveID: "o2"},
		{SeasonID: "season-1", Category: "PVP_AIR", Track: domain.TrackIndividual, RecipientID: "kai", Amount: 190, ContractID: "c2", ObjectiveID: "o1"},
	}
	handler := application.NewGetRecipientStandingHandler(
		&recipientSeasonsDouble{season: domain.NewSeason("season-1", domain.SeasonStateActive)},
		&recipientCreditsDouble{credits: credits, completed: map[string]bool{"c1": true, "c2": true}},
		&recipientBucketsDouble{byCategory: map[string][]domain.Standing{"PVP_AIR": {
			{SeasonID: "season-1", Category: "PVP_AIR", Track: domain.TrackIndividual, RecipientID: "kai", Total: 190},
			{SeasonID: "season-1", Category: "PVP_AIR", Track: domain.TrackIndividual, RecipientID: "mira", Total: 120},
		}}})
	return recipientStandingServer(boundarySession{playerID: "player-1"}, handler)
}

type recipientRankEntry struct {
	Rank     int    `json:"rank"`
	Total    int    `json:"total"`
	Category string `json:"category"`
}

type recipientStandingBody struct {
	SeasonID   string               `json:"season_id"`
	Recipient  string               `json:"recipient_id"`
	Overall    recipientRankEntry   `json:"overall"`
	Categories []recipientRankEntry `json:"categories"`
}

// A member reads a named recipient's overall and per-category ranks.
func TestRecipientStanding_ReturnsRecipientRanks(t *testing.T) {
	// Arrange
	server := recipientMother()
	defer server.Close()
	req, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/missions/seasons/season-1/standings/recipients/kai", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer any")

	// Act
	resp, err := http.DefaultClient.Do(req)

	// Assert
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var body recipientStandingBody
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "season-1", body.SeasonID)
	require.Equal(t, "kai", body.Recipient)
	require.Equal(t, 2, body.Overall.Rank)
	require.Equal(t, 190, body.Overall.Total)
	require.Len(t, body.Categories, 1)
	require.Equal(t, "PVP_AIR", body.Categories[0].Category)
	require.Equal(t, 1, body.Categories[0].Rank)
	require.Equal(t, 190, body.Categories[0].Total)
}

// Absent recipient, unknown season, and missing session fail closed.
func TestRecipientStanding_ErrorMapping(t *testing.T) {
	// Arrange
	server := recipientMother()
	defer server.Close()
	cases := []struct {
		name, url, auth string
		status          int
		code            string
	}{
		{"absent-recipient", "/api/v1/missions/seasons/season-1/standings/recipients/player-9", "Bearer any", http.StatusNotFound, "STANDING_NOT_FOUND"},
		{"unknown-season", "/api/v1/missions/seasons/season-x/standings/recipients/kai", "Bearer any", http.StatusNotFound, "SEASON_NOT_FOUND"},
		{"missing-session", "/api/v1/missions/seasons/season-1/standings/recipients/kai", "", http.StatusUnauthorized, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			req, err := http.NewRequest(http.MethodGet, server.URL+tc.url, nil)
			require.NoError(t, err)
			if tc.auth != "" {
				req.Header.Set("Authorization", tc.auth)
			}
			// Act
			resp, err := http.DefaultClient.Do(req)
			// Assert
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, tc.status, resp.StatusCode)
			if tc.code != "" {
				var body map[string]string
				require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
				require.Equal(t, tc.code, body["code"])
			}
		})
	}
}
