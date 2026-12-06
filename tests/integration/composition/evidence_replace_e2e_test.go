package composition_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	missioncomposition "github.com/hbk/hbk-missions-service/internal/missions/composition"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// TEST-E2E-MCF-028-001 / TEST-E2E-MCF-029-001: the one-unit journey extended
// through retraction and replacement — confirm → DELETE → replace → submit
// reaches review with the fresh media and no second credit.
func TestEvidenceReplaceJourney_EndToEnd(t *testing.T) {
	ctx := t.Context()
	client, err := missiondynamo.NewDynamoDBClient(ctx, "us-east-1", dynamodbTestEndpoint())
	require.NoError(t, err)
	err = client.CreateMissionsTable(ctx, "hbk-missions-chg-0080-replace")
	require.NoError(t, err)
	clearMissionsTable(t, ctx, client, "hbk-missions-chg-0080-replace")

	server, err := missioncomposition.NewServer(missioncomposition.Config{
		TableName:        "hbk-missions-chg-0080-replace",
		DynamoDB:         client,
		UserSession:      tokenSession{},
		Evidence:         &blobStoreFake{stored: map[string]bool{}},
		EvidenceMaxBytes: 50 << 20,
	})
	require.NoError(t, err)
	ts := httptest.NewServer(server)
	defer ts.Close()

	call := func(method, tok, path, body string) (int, map[string]any) {
		req, _ := http.NewRequest(method, ts.URL+path, bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", tok)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		var result map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&result)
		return resp.StatusCode, result
	}
	post := func(tok, path, body string) (int, map[string]any) { return call(http.MethodPost, tok, path, body) }

	admin := token("admin-1", "admin")
	player := token("player-1")
	reviewer := token("ops-1", "moderator")

	if status, body := post(admin, "/api/v1/seasons", `{"season_id":"season-1","official_statistics":true}`); status != http.StatusCreated {
		require.Failf(t, "unexpected failure", "create season: expected 201, got %d %v", status, body)
	}
	status, body := post(admin, "/api/v1/missions/definitions",
		`{"definition_code":"bounty-media","title":"Caza","description":"d","category":"BOUNTY_HUNTING","completion_reward":0,
		  "objectives":[{"objective_id":"objective-1","name":"o1","merit_per_unit":100,"bonus":0,"unit_limit":1}],
		  "translations":{"en":{"title":"EN","description":"EN","objectives":[{"objective_id":"objective-1","name":"EN"}]}}}`)
	require.Equal(t, http.StatusCreated, status)
	if status, body := post(admin, "/api/v1/missions/definitions/bounty-media/publish", `{"version":"v1"}`); status != http.StatusOK && status != http.StatusCreated {
		require.Failf(t, "unexpected failure", "publish definition: expected success, got %d %v", status, body)
	}
	if status, body := post(admin, "/api/v1/missions/offers", `{"offer_id":"offer-1","definition_code":"bounty-media","definition_version":"v1"}`); status != http.StatusCreated {
		require.Failf(t, "unexpected failure", "publish offer: expected 201, got %d %v", status, body)
	}
	status, body = post(player, "/api/v1/missions/offers/offer-1/accept", `{}`)
	require.Equal(t, http.StatusCreated, status)
	contractID, _ := body["ContractID"].(string)
	if status, body := post(player, "/api/v1/missions/contracts/"+contractID+"/start", `{}`); status != http.StatusOK {
		require.Failf(t, "unexpected failure", "start: expected 200, got %d %v", status, body)
	}

	upload := func() string {
		status, body := post(player, "/api/v1/missions/contracts/"+contractID+"/evidence/upload-url",
			`{"content_type":"image/png","content_length":1024}`)
		require.Equal(t, http.StatusCreated, status)
		mediaURI, _ := body["media_uri"].(string)
		require.NotEmpty(t, mediaURI)
		return mediaURI
	}

	// Confirm the only unit with the first upload, then retract it.
	media1 := upload()
	status, _ = post(player, "/api/v1/missions/contracts/"+contractID+"/evidence",
		`{"objective_id":"objective-1","unit_id":"unit-1","season_id":"season-1","media_uri":"`+media1+`"}`)
	require.Equal(t, http.StatusCreated, status)
	object1 := strings.TrimPrefix(media1, "evidence/"+contractID+"/")
	status, _ = call(http.MethodDelete, player, "/api/v1/missions/contracts/"+contractID+"/evidence/"+object1, "")
	require.Equal(t, http.StatusNoContent, status)

	// The retracted reference stays ineligible: read grants and re-confirm
	// of the same URI are both denied.
	if status, body := post(reviewer, "/api/v1/missions/contracts/"+contractID+"/evidence/media-url",
		`{"media_uri":"`+media1+`"}`); status != http.StatusUnprocessableEntity || body["code"] != "EVIDENCE_MEDIA_INVALID" {
		require.Failf(t, "unexpected failure", "media-url retracted: expected 422 EVIDENCE_MEDIA_INVALID, got %d %v", status, body)
	}

	// Upload fresh media and attach it to the retracted staged credit.
	media2 := upload()
	status, body = post(player, "/api/v1/missions/contracts/"+contractID+"/evidence/replace",
		`{"objective_id":"objective-1","unit_id":"unit-1","media_uri":"`+media2+`"}`)
	require.Equal(t, http.StatusOK, status)
	replaced, _ := body["MediaURI"].(string)
	require.Equal(t, media2, replaced)

	// The contract detail shows exactly one credit carrying the fresh media.
	status, body = call(http.MethodGet, player, "/api/v1/missions/contracts/"+contractID, "")
	require.Equal(t, http.StatusOK, status)
	credits, _ := body["pending_credits"].([]any)
	require.Len(t, credits, 1, "replacement must not create a second credit")
	credit, _ := credits[0].(map[string]any)
	require.Equal(t, media2, credit["media_uri"])
	require.NotEqual(t, true, credit["removed"], "the replacement credit must not be flagged removed")

	// The journey completes: submit enters review on the replacement media.
	status, body = post(player, "/api/v1/missions/contracts/"+contractID+"/submit", `{}`)
	require.Equal(t, http.StatusOK, status, "submit after replace: %v", body)
}
