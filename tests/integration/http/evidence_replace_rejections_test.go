package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missionhttp "github.com/hbk/hbk-missions-service/internal/missions/interface/http"
)

// TEST-HTTP-MCF-029-003: a unit whose media is still live cannot be replaced
// — 422 EVIDENCE_MEDIA_INVALID.
func TestEvidenceReplace_RejectsLiveMedia(t *testing.T) {
	// Arrange — contract with a live (never retracted) staged credit.
	contract := inProgressContract()
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	live, err := domain.NewMediaURI("evidence/contract-1/live", "contract-1")
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-1", live, season)
	require.NoError(t, err)
	blobs := &evidenceBlobFake{exists: map[string]bool{
		"evidence/contract-1/new": true,
	}}
	writer := &stagedContractWriter{}
	server := newReplaceTestServer(roleSessionFake{playerID: "player-1"}, contract, blobs, writer)
	defer server.Close()

	// Act
	resp := postReplace(t, server,
		`{"objective_id":"objective-1","unit_id":"unit-1","media_uri":"evidence/contract-1/new"}`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "EVIDENCE_MEDIA_INVALID", body["code"])
	require.Nil(t, writer.saved)
}

// TEST-HTTP-MCF-029-004: replacement media must exist in storage — a missing
// object resolves 422 EVIDENCE_MEDIA_INVALID before persistence.
func TestEvidenceReplace_RejectsMissingObject(t *testing.T) {
	// Arrange
	contract := replaceableContract(t)
	blobs := &evidenceBlobFake{exists: map[string]bool{}}
	writer := &stagedContractWriter{}
	server := newReplaceTestServer(roleSessionFake{playerID: "player-1"}, contract, blobs, writer)
	defer server.Close()

	// Act
	resp := postReplace(t, server,
		`{"objective_id":"objective-1","unit_id":"unit-1","media_uri":"evidence/contract-1/ghost"}`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "EVIDENCE_MEDIA_INVALID", body["code"])
	require.Nil(t, writer.saved)
}

// TEST-HTTP-MCF-029-005: a retracted reference can never be re-attached —
// the durable retraction set rejects it even though the unit is retracted.
func TestEvidenceReplace_RejectsRetractedTarget(t *testing.T) {
	// Arrange — the old (retracted) URI is offered as the replacement.
	contract := replaceableContract(t)
	blobs := &evidenceBlobFake{exists: map[string]bool{
		"evidence/contract-1/old": true,
	}}
	writer := &stagedContractWriter{}
	server := newReplaceTestServer(roleSessionFake{playerID: "player-1"}, contract, blobs, writer)
	defer server.Close()

	// Act
	resp := postReplace(t, server,
		`{"objective_id":"objective-1","unit_id":"unit-1","media_uri":"evidence/contract-1/old"}`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "EVIDENCE_MEDIA_INVALID", body["code"])
	require.Nil(t, writer.saved)
}

// TEST-HTTP-MCF-029-006: a malformed body resolves 400 before any use-case
// effect.
func TestEvidenceReplace_RejectsMalformedBody(t *testing.T) {
	// Arrange
	contract := replaceableContract(t)
	writer := &stagedContractWriter{}
	server := newReplaceTestServer(roleSessionFake{playerID: "player-1"}, contract,
		&evidenceBlobFake{exists: map[string]bool{}}, writer)
	defer server.Close()

	// Act
	resp := postReplace(t, server, `{"objective_id":`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	require.Nil(t, writer.saved)
}

// TEST-HTTP-MCF-029-007: without a caller identity in context the handler
// fails closed with 401.
func TestEvidenceReplace_MissingCallerIdentityReturn401(t *testing.T) {
	// Arrange — the handler mounted without the auth middleware.
	handler := missionhttp.ReplaceEvidenceHandler(nil)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/missions/contracts/contract-1/evidence/replace",
		strings.NewReader(`{"objective_id":"objective-1","unit_id":"unit-1","media_uri":"evidence/contract-1/x"}`))
	req.Header.Set("Content-Type", "application/json")

	// Act
	handler.ServeHTTP(recorder, req)

	// Assert
	require.Equal(t, http.StatusUnauthorized, recorder.Code)
}
