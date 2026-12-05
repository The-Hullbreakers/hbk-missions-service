package composition_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	missioncomposition "github.com/hbk/hbk-missions-service/internal/missions/composition"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// TEST-E2E-MCF-024-001: through the real public composition, a member cannot
// recreate a resolved dispute or overwrite moderator attribution.
func TestDisputeResolutionJourney_ReraiseCannotEraseModeration(t *testing.T) {
	// Arrange
	client, table := chg0053Table(t, "e2e-dispute-resolution")
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("objective-1", "objective-1", "", "BOUNTY_HUNTING", 100, 0, 0),
	})
	require.NoError(t, err)
	contract.Terms = terms
	member, err := domain.NewCallerIdentity("player-1", nil, nil)
	require.NoError(t, err)
	require.NoError(t, contract.Start(member))
	contractStore := missiondynamo.NewContractStore(client, table)
	require.NoError(t, contractStore.Save(contract))
	server, err := missioncomposition.NewServer(missioncomposition.Config{
		TableName:   table,
		DynamoDB:    client,
		UserSession: tokenSession{},
	})
	require.NoError(t, err)
	ts := httptest.NewServer(server)
	defer ts.Close()
	post := func(tok, path, body string) (int, []byte) {
		req, err := http.NewRequest(http.MethodPost, ts.URL+path, bytes.NewReader([]byte(body)))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", tok)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		payload, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		return resp.StatusCode, payload
	}
	player := token("player-1")
	moderator := token("mod-1", "moderator")

	status, payload := post(player, "/api/v1/missions/contracts/contract-1/disputes",
		`{"objective_id":"objective-1","reason":"first reason"}`)
	require.Equal(t, http.StatusCreated, status)
	var raised struct {
		DisputeID string `json:"dispute_id"`
	}
	require.NoError(t, json.Unmarshal(payload, &raised))
	require.NotEmpty(t, raised.DisputeID)

	// Act — resolve once, then attempt to create the same deterministic dispute again.
	status, _ = post(moderator, "/api/v1/missions/contracts/contract-1/disputes/"+raised.DisputeID+"/resolve", `{}`)
	require.Equal(t, http.StatusOK, status)
	status, _ = post(player, "/api/v1/missions/contracts/contract-1/disputes",
		`{"objective_id":"objective-1","reason":"replacement reason"}`)

	// Assert
	require.Equal(t, http.StatusUnprocessableEntity, status)
	stored, err := contractStore.Get("contract-1")
	require.NoError(t, err)
	disputes := stored.Disputes()
	require.Len(t, disputes, 1)
	require.Equal(t, domain.DisputeResolved, disputes[0].State)
	require.Equal(t, "mod-1", disputes[0].ResolvedBy)
	require.Equal(t, "first reason", disputes[0].Reason)
}
