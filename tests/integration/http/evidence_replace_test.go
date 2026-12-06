package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missionhttp "github.com/hbk/hbk-missions-service/internal/missions/interface/http"
)

// replaceableContract builds an IN_PROGRESS contract whose single staged
// credit carries retracted media — the shape a completed removal leaves.
func replaceableContract(t *testing.T) *domain.MissionContract {
	t.Helper()
	contract := inProgressContract()
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	old, err := domain.NewMediaURI("evidence/contract-1/old", "contract-1")
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-1", old, season)
	require.NoError(t, err)
	require.NoError(t, contract.RemoveEvidence(old))
	return contract
}

func newReplaceTestServer(session roleSessionFake, contract *domain.MissionContract,
	blobs *evidenceBlobFake, writer *stagedContractWriter) *httptest.Server {
	app := application.NewReplaceEvidenceHandler(fixedContractStore{contract: contract}, writer, blobs)
	auth := missionhttp.NewAuthMiddleware(session)
	mux := http.NewServeMux()
	mux.Handle("POST /api/v1/missions/contracts/{contract_id}/evidence/replace",
		auth.Authenticate(missionhttp.ReplaceEvidenceHandler(app)))
	return httptest.NewServer(mux)
}

func postReplace(t *testing.T, server *httptest.Server, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost,
		server.URL+"/api/v1/missions/contracts/contract-1/evidence/replace", strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer valid-token")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

// TEST-HTTP-MCF-029-001: an authorized member attaches fresh stored media to
// the retracted staged credit — 200 with the updated credit projection.
func TestEvidenceReplace_MemberReplacesRetractedMedia(t *testing.T) {
	// Arrange
	contract := replaceableContract(t)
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
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var credit map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&credit))
	require.Equal(t, "evidence/contract-1/new", credit["MediaURI"])
	require.Equal(t, false, credit["Removed"])
	require.NotNil(t, writer.saved)
	pending := writer.saved.PendingCredits()
	require.Len(t, pending, 1)
	require.Equal(t, domain.MediaURI("evidence/contract-1/new"), pending[0].MediaURI)
	require.False(t, pending[0].Removed)
}

// TEST-HTTP-MCF-029-002: a caller outside the roster is denied — 403 and
// nothing persists.
func TestEvidenceReplace_RejectsOutsider(t *testing.T) {
	// Arrange
	contract := replaceableContract(t)
	blobs := &evidenceBlobFake{exists: map[string]bool{
		"evidence/contract-1/new": true,
	}}
	writer := &stagedContractWriter{}
	server := newReplaceTestServer(roleSessionFake{playerID: "player-9"}, contract, blobs, writer)
	defer server.Close()

	// Act
	resp := postReplace(t, server,
		`{"objective_id":"objective-1","unit_id":"unit-1","media_uri":"evidence/contract-1/new"}`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "FORBIDDEN", body["code"])
	require.Nil(t, writer.saved)
}
