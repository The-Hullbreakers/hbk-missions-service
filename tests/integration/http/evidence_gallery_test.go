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

// TEST-0083-HTTP-001: a team member obtains a media read grant for
// evidence a teammate staged — attachment is contract-scoped.
func TestEvidenceGallery_MemberReadsTeammateMedia(t *testing.T) {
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
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Contains(t, body["download_url"], "evidence/contract-1/abc")
}

// TEST-0083-HTTP-002: attached evidence stays readable on a COMPLETED
// contract.
func TestEvidenceGallery_MemberReadsCompletedContractMedia(t *testing.T) {
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractCompleted, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "player-1", MediaURI: "evidence/contract-1/abc", ConfirmationID: "conf-1"}})
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, contract, blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
}

// TEST-0083-HTTP-003: an unattached contract-prefix object is denied to a
// member exactly like before — 403, existence never consulted.
func TestEvidenceGallery_MemberDeniedUnattachedObject(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/ghost": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/ghost"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}

// TEST-0083-HTTP-004: member and reviewer details both expose
// evidence_media for the attached entries.
func galleryDetailServer(session boundarySession, contract *domain.MissionContract) *httptest.Server {
	app := application.NewGetContractHandler(&detailReader{contract: contract})
	auth := missionhttp.NewAuthMiddleware(session)
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/missions/contracts/{contract_id}",
		auth.Authenticate(missionhttp.ContractDetailHandler(app)))
	return httptest.NewServer(mux)
}

func TestEvidenceGallery_MemberDetailExposesEvidenceMedia(t *testing.T) {
	server := galleryDetailServer(boundarySession{playerID: "player-2"}, teamGalleryContract())
	defer server.Close()

	resp := getContractDetail(t, server, "contract-1")
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	var detail contractDetail
	err := json.NewDecoder(resp.Body).Decode(&detail)
	require.NoError(t, err)
	require.Len(t, detail.EvidenceMedia, 1)
	require.Equal(t, "evidence/contract-1/abc-123", detail.EvidenceMedia[0].MediaURI)
	require.Equal(t, "objective-1", detail.EvidenceMedia[0].ObjectiveID)
	require.Equal(t, "unit-1", detail.EvidenceMedia[0].UnitID)
	require.Equal(t, "team-1", detail.EvidenceMedia[0].RecipientID)
}

func TestEvidenceGallery_ReviewerDetailExposesEvidenceMedia(t *testing.T) {
	server := galleryDetailServer(boundarySession{playerID: "mod-1", roles: []any{"moderator"}}, teamGalleryContract())
	defer server.Close()

	resp := getContractDetail(t, server, "contract-1")
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	var detail contractDetail
	err := json.NewDecoder(resp.Body).Decode(&detail)
	require.NoError(t, err)
	require.Len(t, detail.EvidenceMedia, 1)
	require.Equal(t, "evidence/contract-1/abc-123", detail.EvidenceMedia[0].MediaURI)
}

// teamGalleryContract stages team media through the real confirm path so
// the manifest entry carries the team recipient.
func teamGalleryContract() *domain.MissionContract {
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1", "player-2"})
	contract.TeamID = "team-1"
	objective := domain.NewObjectiveNamed("objective-1", "objective-1", "", "BOUNTY_HUNTING", 100, 0, 0)
	terms, _ := domain.NewContractTerms([]domain.Objective{objective})
	contract.Terms = terms
	member, _ := domain.NewCallerIdentity("player-1", nil, nil)
	_ = contract.Start(member)
	media, _ := domain.NewMediaURI("evidence/contract-1/abc-123", "contract-1")
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	_, _ = contract.ConfirmWithMedia("objective-1", "unit-1", media, season)
	return contract
}
