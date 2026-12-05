package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	missionhttp "github.com/hbk/hbk-missions-service/internal/missions/interface/http"
)

// TEST-HTTP-MCF-024-008: resolution is forbidden before touching storage when
// the authenticated caller is not a reviewer.
func TestDisputeEndpoint_ResolveRejectsMember(t *testing.T) {
	// Arrange
	store := &disputeStore{contract: disputedContractFixture()}
	app := application.NewResolveDisputeHandler(store, store)
	auth := missionhttp.NewAuthMiddleware(memberSession{})
	server := httptest.NewServer(auth.Authenticate(missionhttp.ResolveDisputeHandler(app)))
	defer server.Close()

	// Act
	resp := postJSON(t, server, "/api/v1/missions/contracts/contract-1/disputes/dispute-1/resolve", `{}`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "FORBIDDEN", body["code"])
}

// TEST-HTTP-MCF-024-009: resolving an absent dispute returns 404.
func TestDisputeEndpoint_ResolveMissingDisputeReturns404(t *testing.T) {
	// Arrange
	store := &disputeStore{contract: disputedContractFixture()}
	app := application.NewResolveDisputeHandler(store, store)
	auth := missionhttp.NewAuthMiddleware(moderatorSession{})
	server := httptest.NewServer(auth.Authenticate(missionhttp.ResolveDisputeHandler(app)))
	defer server.Close()

	// Act
	resp := postJSON(t, server, "/api/v1/missions/contracts/contract-1/disputes/missing/resolve", `{}`)
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "DISPUTE_NOT_FOUND", body["code"])
}

// TEST-HTTP-MCF-024-010: dispute endpoints fail closed without caller identity.
func TestDisputeHandlers_MissingCallerIdentityReturn401(t *testing.T) {
	tests := []struct {
		name    string
		handler http.Handler
		method  string
		path    string
		body    string
	}{
		{
			name:    "raise",
			handler: missionhttp.RaiseDisputeHandler(nil),
			method:  http.MethodPost,
			path:    "/api/v1/missions/contracts/contract-1/disputes",
			body:    `{"objective_id":"obj-a","reason":"contested"}`,
		},
		{
			name:    "resolve",
			handler: missionhttp.ResolveDisputeHandler(nil),
			method:  http.MethodPost,
			path:    "/api/v1/missions/contracts/contract-1/disputes/dispute-1/resolve",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			recorder := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))

			// Act
			tc.handler.ServeHTTP(recorder, req)

			// Assert
			require.Equal(t, http.StatusUnauthorized, recorder.Code)
			var body map[string]string
			require.NoError(t, json.NewDecoder(recorder.Body).Decode(&body))
			require.Equal(t, "UNAUTHORIZED", body["code"])
		})
	}

	t.Run("list", func(t *testing.T) {
		// Arrange
		handler := missionhttp.ListDisputesHandler(nil)
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/missions/contracts/contract-1/disputes", nil)

		// Act
		handler.ServeHTTP(recorder, req)

		// Assert
		require.Equal(t, http.StatusUnauthorized, recorder.Code)
		var body map[string]string
		require.NoError(t, json.NewDecoder(recorder.Body).Decode(&body))
		require.Equal(t, "UNAUTHORIZED", body["code"])
	})
}
