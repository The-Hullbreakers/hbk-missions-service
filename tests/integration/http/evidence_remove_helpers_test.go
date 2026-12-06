package http_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missionhttp "github.com/hbk/hbk-missions-service/internal/missions/interface/http"
)

// retractionMarkerFake is an EvidenceRetractionMarker double for boundary tests.
type retractionMarkerFake struct {
	marked    []domain.MediaURI
	withdrawn []domain.MediaURI
}

func (m *retractionMarkerFake) MarkRetracted(uri domain.MediaURI) error {
	m.marked = append(m.marked, uri)
	return nil
}

func (m *retractionMarkerFake) WithdrawRetracted(uri domain.MediaURI) error {
	m.withdrawn = append(m.withdrawn, uri)
	return nil
}

// newRemovalTestServer wires the evidence read and removal routes the way
// the composition does.
func newRemovalTestServer(session roleSessionFake, contract *domain.MissionContract,
	blobs *evidenceBlobFake, writer *stagedContractWriter) *httptest.Server {
	read := application.NewRequestEvidenceReadHandler(fixedContractStore{contract: contract}, blobs)
	remove := application.NewRemoveEvidenceHandler(fixedContractStore{contract: contract}, writer, &retractionMarkerFake{}, blobs)
	auth := missionhttp.NewAuthMiddleware(session)

	mux := http.NewServeMux()
	mux.Handle("POST /api/v1/missions/contracts/{contract_id}/evidence/media-url",
		auth.Authenticate(missionhttp.RequestEvidenceReadHandler(read)))
	mux.Handle("DELETE /api/v1/missions/contracts/{contract_id}/evidence/{object_id}",
		auth.Authenticate(missionhttp.RemoveEvidenceHandler(remove)))
	return httptest.NewServer(mux)
}

func deleteEvidence(t *testing.T, server *httptest.Server, contractID, objectID string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodDelete,
		server.URL+"/api/v1/missions/contracts/"+contractID+"/evidence/"+objectID, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer any")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

// removedCreditContract builds an IN_PROGRESS contract whose pending credit already carries the removed flag.
func removedCreditContract() *domain.MissionContract {
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	return domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "player-1", MediaURI: "evidence/contract-1/abc",
			ConfirmationID: "conf-1", Removed: true}})
}
