package http_test

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"net/http"
	"testing"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

func TestMediaURLEndpoint_ReviewerGetsReadGrant(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	session := roleSessionFake{playerID: "ops-1", roles: map[string]bool{"moderator": true}}
	server := newMediaTestServer(session, inProgressContract(), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Contains(t, body["download_url"], "evidence/contract-1/abc")
}

// stagedMediaContract returns an IN_PROGRESS contract whose pending credit
// records the member's media reference.
func stagedMediaContract(t *testing.T) *domain.MissionContract {
	t.Helper()
	contract := inProgressContract()
	media, err := domain.NewMediaURI("evidence/contract-1/abc", "contract-1")
	require.NoError(t, err)
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-1", media, season)
	require.NoError(t, err)
	return contract
}

// A member reads back the media recorded on their own staged credit.
func TestMediaURLEndpoint_MemberReadsOwnStagedMedia(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Contains(t, body["download_url"], "evidence/contract-1/abc")
}

// A member is denied when no pending credit staged under their own
// recipient records the reference.
func TestMediaURLEndpoint_MemberDenied(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, inProgressContract(), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}

// Attached evidence is contract-scoped: media staged under another
// recipient is still contract evidence the roster member may read.
func TestMediaURLEndpoint_MemberReadsOtherRecipientMedia(t *testing.T) {
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "player-2", MediaURI: "evidence/contract-1/abc", ConfirmationID: "conf-1"}})
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, contract, blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
}

// A real team contract: team credits accrue under the team recipient, but
// the media is attached to the shared contract — any member may read it.
func TestMediaURLEndpoint_TeamMemberReadsTeamMedia(t *testing.T) {
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1", "player-2"},
		domain.ContractInProgress, true, "team-1", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "team-1", MediaURI: "evidence/contract-1/abc", ConfirmationID: "conf-1"}})
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-2"}, contract, blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
}

// A member cannot probe objects outside the contract prefix.
func TestMediaURLEndpoint_MemberForeignURIRejected(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-9/x": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-9/x"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Equal(t, "EVIDENCE_MEDIA_INVALID", body["code"])
}

// A non-member without a privileged role is denied even for staged media.
func TestMediaURLEndpoint_OutsiderDenied(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-9"}, stagedMediaContract(t), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}
