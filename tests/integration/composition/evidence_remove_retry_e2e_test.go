package composition_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/require"

	missioncomposition "github.com/hbk/hbk-missions-service/internal/missions/composition"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// TEST-0081-E2E-002: the removal retry journey — when the best-effort blob
// delete fails after the flag commits, a repeated DELETE resolves 204,
// removes the blob, and leaves no retraction tombstone behind, so the
// contract can still be replaced and submitted.
func TestEvidenceRemoveRetryJourney_EndToEnd(t *testing.T) {
	ctx := context.Background()
	client, err := missiondynamo.NewDynamoDBClient(ctx, "us-east-1", dynamodbTestEndpoint())
	require.NoError(t, err)
	const table = "hbk-missions-chg-0081-retry"
	err = client.CreateMissionsTable(ctx, table)
	require.NoError(t, err)
	clearMissionsTable(t, ctx, client, table)

	blobs := &blobStoreFake{stored: map[string]bool{}, deleteFailures: 1}
	server, err := missioncomposition.NewServer(missioncomposition.Config{
		TableName:        table,
		DynamoDB:         client,
		UserSession:      tokenSession{},
		Evidence:         blobs,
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

	if status, body := post(admin, "/api/v1/seasons", `{"season_id":"season-1","official_statistics":true}`); status != http.StatusCreated {
		require.Failf(t, "unexpected failure", "create season: expected 201, got %d %v", status, body)
	}
	if status, body := post(admin, "/api/v1/missions/definitions",
		`{"definition_code":"bounty-media","title":"Caza","description":"d","category":"BOUNTY_HUNTING","completion_reward":0,
		  "objectives":[{"objective_id":"objective-1","name":"o1","merit_per_unit":100,"bonus":0,"unit_limit":1}],
		  "translations":{"en":{"title":"EN","description":"EN","objectives":[{"objective_id":"objective-1","name":"EN"}]}}}`); status != http.StatusCreated {
		require.Failf(t, "unexpected failure", "create definition: expected 201, got %d %v", status, body)
	}
	if status, body := post(admin, "/api/v1/missions/definitions/bounty-media/publish", `{"version":"v1"}`); status != http.StatusOK && status != http.StatusCreated {
		require.Failf(t, "unexpected failure", "publish definition: expected success, got %d %v", status, body)
	}
	if status, body := post(admin, "/api/v1/missions/offers", `{"offer_id":"offer-1","definition_code":"bounty-media","definition_version":"v1"}`); status != http.StatusCreated {
		require.Failf(t, "unexpected failure", "publish offer: expected 201, got %d %v", status, body)
	}
	_, body := post(player, "/api/v1/missions/offers/offer-1/accept", `{}`)
	contractID, _ := body["ContractID"].(string)
	if status, _ := post(player, "/api/v1/missions/contracts/"+contractID+"/start", `{}`); status != http.StatusOK {
		require.Failf(t, "unexpected failure", "start: expected 200")
	}

	upload := func() string {
		status, body := post(player, "/api/v1/missions/contracts/"+contractID+"/evidence/upload-url",
			`{"content_type":"image/png","content_length":1024}`)
		require.Equal(t, http.StatusCreated, status)
		mediaURI, _ := body["media_uri"].(string)
		return mediaURI
	}

	// Confirm the only unit, then retract — the armed delete failure leaves
	// the blob in storage while the credit is flagged removed.
	media1 := upload()
	status, _ := post(player, "/api/v1/missions/contracts/"+contractID+"/evidence",
		`{"objective_id":"objective-1","unit_id":"unit-1","season_id":"season-1","media_uri":"`+media1+`"}`)
	require.Equal(t, http.StatusCreated, status)
	object1 := strings.TrimPrefix(media1, "evidence/"+contractID+"/")

	status, _ = call(http.MethodDelete, player, "/api/v1/missions/contracts/"+contractID+"/evidence/"+object1, "")
	require.Equal(t, http.StatusNoContent, status)
	require.True(t, blobs.stored[media1], "the armed delete failure must leave the blob")

	// The retry deletes the blob and resolves 204 — not the old dead end.
	status, _ = call(http.MethodDelete, player, "/api/v1/missions/contracts/"+contractID+"/evidence/"+object1, "")
	require.Equal(t, http.StatusNoContent, status)
	require.False(t, blobs.stored[media1], "the retry must remove the blob")

	// The retraction tombstone is withdrawn — no residue can wedge later
	// credit-bearing writes on this contract.
	out, err := client.Client().GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(table),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "EVIDENCE_OBJECT"},
			"SK": &types.AttributeValueMemberS{Value: media1},
		},
		ConsistentRead: aws.Bool(true),
	})
	require.NoError(t, err)
	require.Nil(t, out.Item, "the tombstone must be withdrawn after the retry delete")

	// The contract recovers fully: replace the retracted media and submit.
	media2 := upload()
	status, body = post(player, "/api/v1/missions/contracts/"+contractID+"/evidence/replace",
		`{"objective_id":"objective-1","unit_id":"unit-1","media_uri":"`+media2+`"}`)
	require.Equal(t, http.StatusOK, status, "replace after retry: %v", body)
	status, body = post(player, "/api/v1/missions/contracts/"+contractID+"/submit", `{}`)
	require.Equal(t, http.StatusOK, status, "submit after replace: %v", body)
}
