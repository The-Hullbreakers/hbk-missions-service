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

// TEST-HTTP-MCF-024-005: malformed dispute JSON is rejected before use-case execution.
func TestDisputeEndpoint_RaiseRejectsMalformedJSON(t *testing.T) {
	// Arrange
	store := &disputeStore{contract: disputedContractFixture()}
	app := application.NewRaiseDisputeHandler(store, store)
	auth := missionhttp.NewAuthMiddleware(memberSession{})
	server := httptest.NewServer(auth.Authenticate(missionhttp.RaiseDisputeHandler(app)))
	defer server.Close()

	// Act
	resp := postJSON(t, server, "/api/v1/missions/contracts/contract-1/disputes", `{`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "BAD_REQUEST", body["code"])
}

// TEST-HTTP-MCF-024-006: a non-participant cannot raise a dispute through the boundary.
func TestDisputeEndpoint_RaiseRejectsOutsider(t *testing.T) {
	// Arrange
	store := &disputeStore{contract: disputedContractFixture()}
	app := application.NewRaiseDisputeHandler(store, store)
	auth := missionhttp.NewAuthMiddleware(boundarySession{playerID: "outsider"})
	server := httptest.NewServer(auth.Authenticate(missionhttp.RaiseDisputeHandler(app)))
	defer server.Close()

	// Act
	resp := postJSON(t, server, "/api/v1/missions/contracts/contract-1/disputes",
		`{"objective_id":"obj-a","reason":"not my contract"}`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "FORBIDDEN", body["code"])
}

// TEST-HTTP-MCF-024-007: raising a dispute against a missing contract returns 404.
func TestDisputeEndpoint_RaiseMissingContractReturns404(t *testing.T) {
	// Arrange
	store := &disputeStore{getErr: domain.ErrContractNil}
	app := application.NewRaiseDisputeHandler(store, store)
	auth := missionhttp.NewAuthMiddleware(memberSession{})
	server := httptest.NewServer(auth.Authenticate(missionhttp.RaiseDisputeHandler(app)))
	defer server.Close()

	// Act
	resp := postJSON(t, server, "/api/v1/missions/contracts/missing/disputes",
		`{"objective_id":"obj-a","reason":"missing"}`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "CONTRACT_NOT_FOUND", body["code"])
}
