package composition_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	missioncomposition "github.com/hbk/hbk-missions-service/internal/missions/composition"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// TEST-E2E-MB-003-002: submitting a contract for review frees the member's
// active slot at the public boundary, while the pending attempt continues to
// block retaking the same definition.
func TestSubmitJourney_FreesActiveSlotButKeepsDefinitionBlocked(t *testing.T) {
	// Arrange
	client, table := chg0053Table(t, "e2e-submit-frees-slot")
	seasonStore := missiondynamo.NewSeasonStore(client, table)
	require.NoError(t, seasonStore.Save(domain.NewSeason("season-1", domain.SeasonStateActive)))
	offerStore := missiondynamo.NewOfferStore(client, table)
	pendingOffer := domain.NewMissionOffer("offer-pending", "BOUNTY_HUNTING", "season-1")
	pendingOffer.DefinitionCode = "def-pending"
	pendingOffer.DefinitionVersion = "legacy"
	require.NoError(t, offerStore.Save(pendingOffer))
	otherOffer := domain.NewMissionOffer("offer-other", "BOUNTY_HUNTING", "season-1")
	otherOffer.DefinitionCode = "def-other"
	otherOffer.DefinitionVersion = "legacy"
	require.NoError(t, offerStore.Save(otherOffer))

	contract := domain.NewMissionContract("contract-1", pendingOffer, []string{"player-1"})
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
	policyStore := missiondynamo.NewPolicyStore(client, table)
	require.NoError(t, policyStore.SaveActiveLimit(domain.NewActiveLimitPolicy(1, nil)))
	seedPlayerActive(t, client, table, "player-1", "contract-1")
	seedPlayerReservation(t, client, table, "player-1", "def-pending", "contract-1")

	server, err := missioncomposition.NewServer(missioncomposition.Config{
		TableName:   table,
		DynamoDB:    client,
		UserSession: tokenSession{},
		Evidence:    &blobStoreFake{stored: map[string]bool{"evidence/contract-1/unit-1": true}},
	})
	require.NoError(t, err)
	ts := httptest.NewServer(server)
	defer ts.Close()
	post := func(path, body string) (int, string) {
		req, err := http.NewRequest(http.MethodPost, ts.URL+path, bytes.NewReader([]byte(body)))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", token("player-1"))
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		var payload map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		code, _ := payload["code"].(string)
		return resp.StatusCode, code
	}

	// Act
	evidenceStatus, _ := post("/api/v1/missions/contracts/contract-1/evidence",
		`{"objective_id":"objective-1","unit_id":"unit-1","season_id":"season-1","media_uri":"evidence/contract-1/unit-1"}`)
	submitStatus, _ := post("/api/v1/missions/contracts/contract-1/submit", `{}`)
	retakeStatus, retakeCode := post("/api/v1/missions/offers/offer-pending/accept", `{}`)
	otherStatus, otherCode := post("/api/v1/missions/offers/offer-other/accept", `{}`)

	// Assert
	require.Equal(t, http.StatusCreated, evidenceStatus)
	require.Equal(t, http.StatusOK, submitStatus)
	require.Equal(t, http.StatusUnprocessableEntity, retakeStatus)
	require.Equal(t, "MISSION_DEFINITION_ALREADY_ACTIVE", retakeCode)
	require.Equal(t, http.StatusCreated, otherStatus, "other accept rejected: %s", otherCode)
}
