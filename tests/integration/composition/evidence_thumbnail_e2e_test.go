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

// Evidence thumbnail journey: thumbnail upload grant → media staged →
// member and reviewer read the thumbnail variant → removal deletes both
// objects. DynamoDB Local holds the contract; the blob fake stands in for
// the S3 boundary (the real S3 round-trip lives in the s3 infrastructure
// tests).
func TestEvidenceThumbnailJourney_EndToEnd(t *testing.T) {
	ctx := t.Context()
	client, err := missiondynamo.NewDynamoDBClient(ctx, "us-east-1", dynamodbTestEndpoint())
	require.NoError(t, err)
	err = client.CreateMissionsTable(ctx, "hbk-missions-composition")
	require.NoError(t, err)
	clearMissionsTable(t, ctx, client, "hbk-missions-composition")

	blobs := &blobStoreFake{
		stored:       map[string]bool{},
		contentTypes: map[string]string{},
	}
	server, err := missioncomposition.NewServer(missioncomposition.Config{
		TableName:        "hbk-missions-composition",
		DynamoDB:         client,
		UserSession:      tokenSession{},
		Evidence:         blobs,
		EvidenceMaxBytes: 50 << 20,
	})
	require.NoError(t, err)
	ts := httptest.NewServer(server)
	defer ts.Close()

	post := func(tok, path, body string) (int, map[string]any) {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+path, bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", tok)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		var result map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&result)
		return resp.StatusCode, result
	}

	admin := token("admin-1", "admin")
	player := token("player-1")
	reviewer := token("ops-1", "moderator")

	if status, body := post(admin, "/api/v1/seasons", `{"season_id":"season-1","official_statistics":true}`); status != http.StatusCreated {
		require.Failf(t, "unexpected failure", "create season: expected 201, got %d %v", status, body)
	}
	if status, body := post(admin, "/api/v1/missions/definitions",
		`{"definition_code":"bounty-thumb","title":"Caza","description":"d","category":"BOUNTY_HUNTING","completion_reward":0,
		  "objectives":[{"objective_id":"objective-1","name":"o1","merit_per_unit":100,"bonus":0,"unit_limit":2}],
		  "translations":{"en":{"title":"EN","description":"EN","objectives":[{"objective_id":"objective-1","name":"EN"}]}}}`); status != http.StatusCreated {
		require.Failf(t, "unexpected failure", "create definition: expected 201, got %d %v", status, body)
	}
	if status, body := post(admin, "/api/v1/missions/definitions/bounty-thumb/publish", `{"version":"v1"}`); status != http.StatusOK && status != http.StatusCreated {
		require.Failf(t, "unexpected failure", "publish definition: expected success, got %d %v", status, body)
	}
	if status, body := post(admin, "/api/v1/missions/offers", `{"offer_id":"offer-1","definition_code":"bounty-thumb","definition_version":"v1"}`); status != http.StatusCreated {
		require.Failf(t, "unexpected failure", "publish offer: expected 201, got %d %v", status, body)
	}
	status, body := post(player, "/api/v1/missions/offers/offer-1/accept", `{}`)
	require.Equal(t, http.StatusCreated, status)
	contractID, _ := body["ContractID"].(string)
	if status, body := post(player, "/api/v1/missions/contracts/"+contractID+"/start", `{}`); status != http.StatusOK {
		require.Failf(t, "unexpected failure", "start: expected 200, got %d %v", status, body)
	}

	// Original upload grant, then the evidence is staged so the member's
	// parent is manifest-attached.
	status, body = post(player, "/api/v1/missions/contracts/"+contractID+"/evidence/upload-url",
		`{"content_type":"image/png","content_length":1048576}`)
	require.Equal(t, http.StatusCreated, status)
	mediaURI, _ := body["media_uri"].(string)
	blobs.contentTypes[mediaURI] = "image/png"

	status, body = post(player, "/api/v1/missions/contracts/"+contractID+"/evidence",
		`{"objective_id":"objective-1","unit_id":"unit-1","season_id":"season-1","media_uri":"`+mediaURI+`"}`)
	require.Equal(t, http.StatusCreated, status)

	status, body = post(player, "/api/v1/missions/contracts/"+contractID+"/evidence/thumbnail-url",
		`{"media_uri":"`+mediaURI+`","content_type":"image/webp","content_length":4096}`)
	require.Equal(t, http.StatusCreated, status)
	thumbURI, _ := body["thumbnail_uri"].(string)
	require.Equal(t, mediaURI+".thumb", thumbURI)
	require.Contains(t, body["upload_url"], ".thumb")

	// Grant rejections: a member cannot thumbnail an unattached reference
	// (the manifest gate fires before storage); a second grant for the
	// stored .thumb key is write-once; video types and foreign prefixes
	// stay rejected.
	for _, tc := range []struct {
		body   string
		status int
	}{
		{`{"media_uri":"evidence/` + contractID + `/ghost","content_type":"image/webp","content_length":1024}`, http.StatusForbidden},
		{`{"media_uri":"` + mediaURI + `","content_type":"image/webp","content_length":4096}`, http.StatusUnprocessableEntity},
		{`{"media_uri":"` + mediaURI + `","content_type":"video/mp4","content_length":1024}`, http.StatusBadRequest},
		{`{"media_uri":"evidence/other/x","content_type":"image/webp","content_length":1024}`, http.StatusUnprocessableEntity},
	} {
		if got, _ := post(player, "/api/v1/missions/contracts/"+contractID+"/evidence/thumbnail-url", tc.body); got != tc.status {
			require.Failf(t, "unexpected failure", "thumbnail-url %s: expected %d, got %d", tc.body, tc.status, got)
		}
	}

	status, body = post(player, "/api/v1/missions/contracts/"+contractID+"/evidence/media-url",
		`{"media_uri":"`+mediaURI+`","variant":"thumbnail"}`)
	require.Equal(t, http.StatusOK, status)
	require.Contains(t, body["download_url"], ".thumb")
	require.Equal(t, "image/png", body["media_kind"])

	if status, body := post(reviewer, "/api/v1/missions/contracts/"+contractID+"/evidence/media-url",
		`{"media_uri":"`+mediaURI+`","variant":"thumbnail"}`); status != http.StatusOK || body["media_kind"] != "image/png" {
		require.Failf(t, "unexpected failure", "reviewer thumbnail: expected 200 with media_kind, got %d %v", status, body)
	}
	if status, _ := post(player, "/api/v1/missions/contracts/"+contractID+"/evidence/media-url",
		`{"media_uri":"`+mediaURI+`","variant":"huge"}`); status != http.StatusBadRequest {
		require.Failf(t, "unexpected failure", "unknown variant: expected 400, got %d", status)
	}

	// Removing the evidence deletes both the media object and the thumb.
	req, err := http.NewRequest(http.MethodDelete,
		ts.URL+"/api/v1/missions/contracts/"+contractID+"/evidence/"+strings.TrimPrefix(mediaURI, "evidence/"+contractID+"/"), nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", player)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	resp.Body.Close()
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	require.False(t, blobs.stored[mediaURI], "media object must be deleted")
	require.False(t, blobs.stored[thumbURI], "thumbnail object must be deleted")
}
