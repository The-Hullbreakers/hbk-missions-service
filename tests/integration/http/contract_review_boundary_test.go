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

type reviewContractErrorStore struct {
	contract *domain.MissionContract
	saved    *domain.MissionContract
	credits  []domain.MeritCredit
	getErr   error
}

func (s *reviewContractErrorStore) Get(string) (*domain.MissionContract, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.contract, nil
}
func (s *reviewContractErrorStore) Save(c *domain.MissionContract) error { s.saved = c; return nil }
func (s *reviewContractErrorStore) SaveApproved(c *domain.MissionContract, credits []domain.MeritCredit) error {
	s.saved = c
	s.credits = credits
	return nil
}
func (s *reviewContractErrorStore) SaveRejected(c *domain.MissionContract) error {
	s.saved = c
	return nil
}

func approveBoundaryServer(session boundarySession, store *reviewContractErrorStore) *httptest.Server {
	approve := application.NewApproveContractHandler(store, store)
	auth := missionhttp.NewAuthMiddleware(session)
	return httptest.NewServer(auth.Authenticate(missionhttp.ApproveContractHandler(approve)))
}

// TEST-HTTP-MCF-025-001: malformed approval verdict JSON is rejected before use-case execution.
func TestContractReview_ApproveEndpointRejectsMalformedJSON(t *testing.T) {
	// Arrange
	store := &reviewContractErrorStore{contract: pendingReviewContract(t)}
	server := approveBoundaryServer(boundarySession{playerID: "mod-1", roles: []any{"moderator"}}, store)
	defer server.Close()

	// Act
	resp := postJSON(t, server, "/api/v1/missions/contracts/contract-1/approve", `{`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "BAD_REQUEST", body["code"])
	require.Nil(t, store.saved)
}

// TEST-HTTP-MCF-025-002: rejected-unit references must name both objective and unit.
func TestContractReview_ApproveEndpointRejectsIncompleteUnitReference(t *testing.T) {
	// Arrange
	store := &reviewContractErrorStore{contract: pendingReviewContract(t)}
	server := approveBoundaryServer(boundarySession{playerID: "mod-1", roles: []any{"moderator"}}, store)
	defer server.Close()

	// Act
	resp := postJSON(t, server, "/api/v1/missions/contracts/contract-1/approve",
		`{"rejected_units":[{"objective_id":"objective-1"}]}`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "BAD_REQUEST", body["code"])
	require.Nil(t, store.saved)
}

// TEST-HTTP-MCF-025-003: approval of a missing contract maps to 404 at the boundary.
func TestContractReview_ApproveEndpointMissingContractReturns404(t *testing.T) {
	// Arrange
	store := &reviewContractErrorStore{getErr: domain.ErrContractNil}
	server := approveBoundaryServer(boundarySession{playerID: "mod-1", roles: []any{"moderator"}}, store)
	defer server.Close()

	// Act
	resp := postLifecycle(t, server, "approve")
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "CONTRACT_NOT_FOUND", body["code"])
	require.Nil(t, store.saved)
}

// TEST-HTTP-MCF-025-004: approval and lifecycle transitions fail closed without identity.
func TestContractReviewHandlers_MissingCallerIdentityReturn401(t *testing.T) {
	t.Run("approve", func(t *testing.T) {
		// Arrange
		handler := missionhttp.ApproveContractHandler(nil)
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/missions/contracts/contract-1/approve", nil)

		// Act
		handler.ServeHTTP(recorder, req)

		// Assert
		require.Equal(t, http.StatusUnauthorized, recorder.Code)
		var body map[string]string
		require.NoError(t, json.NewDecoder(recorder.Body).Decode(&body))
		require.Equal(t, "UNAUTHORIZED", body["code"])
	})

	t.Run("transition", func(t *testing.T) {
		// Arrange
		app := application.NewStartContractHandler(nil, nil)
		handler := missionhttp.StartContractHandler(app)
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/missions/contracts/contract-1/start", nil)

		// Act
		handler.ServeHTTP(recorder, req)

		// Assert
		require.Equal(t, http.StatusUnauthorized, recorder.Code)
		var body map[string]string
		require.NoError(t, json.NewDecoder(recorder.Body).Decode(&body))
		require.Equal(t, "UNAUTHORIZED", body["code"])
	})
}
