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

// TEST-HTTP-MCF-024-002: a reviewer can inspect the committed dispute list
// through the public boundary.
func TestDisputeEndpoint_ListReturnsDisputes(t *testing.T) {
	// Arrange
	contract := disputedContractFixture()
	member, _ := domain.NewCallerIdentity("player-1", nil, nil)
	dispute, err := contract.RaiseDispute(member, "obj-a", "contested")
	require.NoError(t, err)
	store := &disputeStore{contract: contract}
	app := application.NewListDisputesHandler(store)
	auth := missionhttp.NewAuthMiddleware(moderatorSession{})
	server := httptest.NewServer(auth.Authenticate(missionhttp.ListDisputesHandler(app)))
	defer server.Close()

	// Act
	resp := getAuthorized(t, server, "/api/v1/missions/contracts/contract-1/disputes")
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var disputes []domain.Dispute
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&disputes))
	require.Len(t, disputes, 1)
	require.Equal(t, dispute.DisputeID, disputes[0].DisputeID)
}

// TEST-HTTP-MCF-024-003: dispute listing remains reviewer-only at the HTTP boundary.
func TestDisputeEndpoint_ListRejectsMember(t *testing.T) {
	// Arrange
	store := &disputeStore{contract: disputedContractFixture()}
	app := application.NewListDisputesHandler(store)
	auth := missionhttp.NewAuthMiddleware(memberSession{})
	server := httptest.NewServer(auth.Authenticate(missionhttp.ListDisputesHandler(app)))
	defer server.Close()

	// Act
	resp := getAuthorized(t, server, "/api/v1/missions/contracts/contract-1/disputes")
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "FORBIDDEN", body["code"])
}

// TEST-HTTP-MCF-024-004: a missing contract is a 404, not a reviewer-facing 422.
func TestDisputeEndpoint_ListMissingContractReturns404(t *testing.T) {
	// Arrange
	store := &disputeStore{getErr: domain.ErrContractNil}
	app := application.NewListDisputesHandler(store)
	auth := missionhttp.NewAuthMiddleware(moderatorSession{})
	server := httptest.NewServer(auth.Authenticate(missionhttp.ListDisputesHandler(app)))
	defer server.Close()

	// Act
	resp := getAuthorized(t, server, "/api/v1/missions/contracts/missing/disputes")
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "CONTRACT_NOT_FOUND", body["code"])
}
