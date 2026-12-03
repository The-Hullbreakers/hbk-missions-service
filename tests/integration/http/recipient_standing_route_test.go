//go:build integration

package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

func recipientRouteFixture(t *testing.T) (*httptest.Server, error) {
	return languageSessionServer(t, previewJourneySession{userID: "viewer-1"}, func(db *missiondynamo.DynamoDBClient, table string) error {
		if err := missiondynamo.NewSeasonStore(db, table).Save(domain.NewSeason("season-1", domain.SeasonStateActive)); err != nil {
			return err
		}
		ledger := missiondynamo.NewMeritLedgerStore(db, table)
		for _, credit := range []domain.MeritCredit{
			{SeasonID: "season-1", Track: domain.TrackIndividual, Category: "PVP_AIR", RecipientID: "mira", Amount: 120, ContractID: "c1", ObjectiveID: "o1", ConfirmationID: "confirm-1"},
			{SeasonID: "season-1", Track: domain.TrackIndividual, Category: "RACING", RecipientID: "mira", Amount: 80, ContractID: "c1", ObjectiveID: "o2", ConfirmationID: "confirm-2"},
			{SeasonID: "season-1", Track: domain.TrackIndividual, Category: "PVP_AIR", RecipientID: "kai", Amount: 190, ContractID: "c2", ObjectiveID: "o1", ConfirmationID: "confirm-3"},
		} {
			if err := ledger.Save(credit); err != nil {
				return err
			}
		}
		return nil
	})
}

func recipientRouteRequest(t *testing.T, server *httptest.Server, path string, auth bool) *http.Response {
	t.Helper()
	request, requestErr := http.NewRequest(http.MethodGet, server.URL+path, nil)
	require.NoError(t, requestErr)
	if auth {
		request.Header.Set("Authorization", "Bearer preview")
	}
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	return response
}

func TestRecipientStandingRoute_ReturnsRecipientRanksThroughComposition(t *testing.T) {
	// Arrange
	server, setupErr := recipientRouteFixture(t)
	require.NoError(t, setupErr)
	// Act
	response := recipientRouteRequest(t, server, "/api/v1/missions/seasons/season-1/standings/recipients/kai", true)
	// Assert
	defer response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode)
	var body struct {
		SeasonID    string `json:"season_id"`
		RecipientID string `json:"recipient_id"`
		Track       string `json:"track"`
		Overall     struct {
			Rank        int    `json:"rank"`
			RecipientID string `json:"recipient_id"`
			Total       int    `json:"total"`
		} `json:"overall"`
		Categories []struct {
			Category string `json:"category"`
			Rank     int    `json:"rank"`
			Total    int    `json:"total"`
		} `json:"categories"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
	require.Equal(t, "season-1", body.SeasonID)
	require.Equal(t, "kai", body.RecipientID)
	require.Equal(t, "INDIVIDUAL", body.Track)
	require.Equal(t, 2, body.Overall.Rank)
	require.Equal(t, "kai", body.Overall.RecipientID)
	require.Equal(t, 190, body.Overall.Total)
	require.Len(t, body.Categories, 1)
	require.Equal(t, "PVP_AIR", body.Categories[0].Category)
	require.Equal(t, 1, body.Categories[0].Rank)
	require.Equal(t, 190, body.Categories[0].Total)
}

func TestRecipientStandingRoute_AbsentRecipientReturns404(t *testing.T) {
	// Arrange
	server, setupErr := recipientRouteFixture(t)
	require.NoError(t, setupErr)
	// Act
	response := recipientRouteRequest(t, server, "/api/v1/missions/seasons/season-1/standings/recipients/player-9", true)
	// Assert
	defer response.Body.Close()
	require.Equal(t, http.StatusNotFound, response.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
	require.Equal(t, "STANDING_NOT_FOUND", body["code"])
}

func TestRecipientStandingRoute_UnknownSeasonReturns404(t *testing.T) {
	// Arrange
	server, setupErr := recipientRouteFixture(t)
	require.NoError(t, setupErr)
	// Act
	response := recipientRouteRequest(t, server, "/api/v1/missions/seasons/season-missing/standings/recipients/kai", true)
	// Assert
	defer response.Body.Close()
	require.Equal(t, http.StatusNotFound, response.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
	require.Equal(t, "SEASON_NOT_FOUND", body["code"])
}

func TestRecipientStandingRoute_RequiresSession(t *testing.T) {
	// Arrange
	server, setupErr := recipientRouteFixture(t)
	require.NoError(t, setupErr)
	// Act
	response := recipientRouteRequest(t, server, "/api/v1/missions/seasons/season-1/standings/recipients/kai", false)
	// Assert
	defer response.Body.Close()
	require.Equal(t, http.StatusUnauthorized, response.StatusCode)
}
