package http_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	missionhttp "github.com/hbk/hbk-missions-service/internal/missions/interface/http"
)

type rankedReaderFake struct {
	latest    string
	placement *application.SeasonRecapPlacement
	acked     map[string]bool
}

func (f *rankedReaderFake) LatestRecapSeason(context.Context) (string, error) {
	return f.latest, nil
}

func (f *rankedReaderFake) PublishedRecapPlacement(_ context.Context, seasonID, playerID string) (*application.SeasonRecapPlacement, error) {
	if f.latest == seasonID && f.placement != nil {
		return f.placement, nil
	}
	return nil, nil
}

func (f *rankedReaderFake) Acknowledged(_ context.Context, playerID, messageID string) (bool, error) {
	return f.acked[playerID+"\x00"+messageID], nil
}

type rankedWriterFake struct {
	acked map[string]bool
	err   error
}

func (f *rankedWriterFake) Acknowledge(_ context.Context, playerID, messageID string) error {
	if f.err != nil {
		return f.err
	}
	f.acked[playerID+"\x00"+messageID] = true
	return nil
}

type rankedSessionFake struct{}

func (rankedSessionFake) GetUserIDFromHeader(header string) (string, map[string]any, error) {
	switch header {
	case "Bearer player-1":
		return "player-1", map[string]any{"roles": "member"}, nil
	case "Bearer player-2":
		return "player-2", map[string]any{"roles": "member"}, nil
	}
	return "", nil, errors.New("unauthorized")
}

func (rankedSessionFake) HasRole(map[string]any, string) bool { return true }

func rankedMux(t *testing.T, reader *rankedReaderFake, writer *rankedWriterFake) *http.ServeMux {
	t.Helper()
	auth := missionhttp.NewAuthMiddleware(rankedSessionFake{})
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/missions/ranked-messages",
		auth.Authenticate(missionhttp.RankedMessagesHandler(application.NewGetRankedMessagesHandler(reader))))
	mux.Handle("PUT /api/v1/missions/ranked-messages/{message_id}/acknowledgement",
		auth.Authenticate(missionhttp.AcknowledgeRankedMessageHandler(
			application.NewAcknowledgeRankedMessageHandler(reader, writer))))
	return mux
}

func TestRankedMessages_WithoutSessionFailsClosed(t *testing.T) {
	// Arrange — handler invoked without authenticated context.
	reader := &rankedReaderFake{acked: map[string]bool{}}
	handler := missionhttp.RankedMessagesHandler(application.NewGetRankedMessagesHandler(reader))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/missions/ranked-messages", nil)
	recorder := httptest.NewRecorder()

	// Act
	handler(recorder, request)

	// Assert
	require.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))
	assert.Equal(t, "private, no-store", recorder.Header().Get("Cache-Control"))
	var body map[string]string
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	assert.Equal(t, "UNAUTHORIZED", body["code"])
}

func TestRankedMessages_ReturnsOrderedContractJSON(t *testing.T) {
	// Arrange — pending recap + intro for player-1.
	reader := &rankedReaderFake{
		latest:    "season-1",
		placement: &application.SeasonRecapPlacement{Rank: 3, Merits: 120, Participants: 48},
		acked:     map[string]bool{},
	}
	server := httptest.NewServer(rankedMux(t, reader, &rankedWriterFake{acked: map[string]bool{}}))
	defer server.Close()

	// Act
	request, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/missions/ranked-messages", nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer player-1")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()

	// Assert
	require.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, "private, no-store", response.Header.Get("Cache-Control"))
	var body struct {
		Messages []map[string]any `json:"messages"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
	require.Len(t, body.Messages, 2)
	assert.Equal(t, map[string]any{
		"id": "season-recap:season-1", "kind": "season_recap", "season_id": "season-1",
		"rank": float64(3), "merits": float64(120), "participants": float64(48),
	}, body.Messages[0])
	assert.Equal(t, map[string]any{"id": "ranked-intro.v1", "kind": "intro"}, body.Messages[1])
}

func TestRankedMessages_EmptyResultIsJSONArrayNotNull(t *testing.T) {
	// Arrange — nothing pending for player-2 (no placement, intro acked).
	reader := &rankedReaderFake{
		latest: "season-1",
		acked: map[string]bool{
			"player-2\x00ranked-intro.v1": true,
		},
	}
	server := httptest.NewServer(rankedMux(t, reader, &rankedWriterFake{acked: map[string]bool{}}))
	defer server.Close()

	// Act
	request, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/missions/ranked-messages", nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer player-2")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()

	// Assert
	require.Equal(t, http.StatusOK, response.StatusCode)
	var body struct {
		Messages []map[string]any `json:"messages"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
	require.NotNil(t, body.Messages, "messages must serialize as [] not null")
	assert.Empty(t, body.Messages)
}

func TestRankedMessages_AcknowledgeReturnsNoContent(t *testing.T) {
	// Arrange — eligible intro acknowledgement.
	reader := &rankedReaderFake{acked: map[string]bool{}}
	writer := &rankedWriterFake{acked: map[string]bool{}}
	server := httptest.NewServer(rankedMux(t, reader, writer))
	defer server.Close()

	// Act
	request, err := http.NewRequest(http.MethodPut,
		server.URL+"/api/v1/missions/ranked-messages/ranked-intro.v1/acknowledgement", nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer player-1")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()

	// Assert
	require.Equal(t, http.StatusNoContent, response.StatusCode)
	assert.True(t, writer.acked["player-1\x00ranked-intro.v1"])
}

func TestRankedMessages_AcknowledgeAcceptsEscapedRecapID(t *testing.T) {
	// Arrange — browsers encode the stable recap id with encodeURIComponent.
	reader := &rankedReaderFake{
		latest:    "season-1",
		placement: &application.SeasonRecapPlacement{Rank: 1, Merits: 10, Participants: 2},
		acked:     map[string]bool{},
	}
	writer := &rankedWriterFake{acked: map[string]bool{}}
	server := httptest.NewServer(rankedMux(t, reader, writer))
	defer server.Close()

	// Act — %3A is the wire form emitted by the web client for the colon.
	request, err := http.NewRequest(http.MethodPut,
		server.URL+"/api/v1/missions/ranked-messages/season-recap%3Aseason-1/acknowledgement", nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer player-1")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()

	// Assert
	require.Equal(t, http.StatusNoContent, response.StatusCode)
	assert.True(t, writer.acked["player-1\x00season-recap:season-1"])
}

func TestRankedMessages_AcknowledgeIneligibleReturnsNotFound(t *testing.T) {
	// Arrange — unknown message ID.
	reader := &rankedReaderFake{acked: map[string]bool{}}
	writer := &rankedWriterFake{acked: map[string]bool{}}
	server := httptest.NewServer(rankedMux(t, reader, writer))
	defer server.Close()

	// Act
	request, err := http.NewRequest(http.MethodPut,
		server.URL+"/api/v1/missions/ranked-messages/bogus/acknowledgement", nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer player-1")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()

	// Assert
	require.Equal(t, http.StatusNotFound, response.StatusCode)
	assert.Equal(t, "application/json", response.Header.Get("Content-Type"))
	assert.Equal(t, "private, no-store", response.Header.Get("Cache-Control"))
	var body map[string]string
	require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
	assert.Equal(t, "RANKED_MESSAGE_NOT_FOUND", body["code"])
	assert.Empty(t, writer.acked, "ineligible IDs write no receipt")
}

func TestRankedMessages_AcknowledgeWithoutSessionFailsClosed(t *testing.T) {
	// Arrange
	reader := &rankedReaderFake{acked: map[string]bool{}}
	writer := &rankedWriterFake{acked: map[string]bool{}}
	server := httptest.NewServer(rankedMux(t, reader, writer))
	defer server.Close()

	// Act — no Authorization header.
	request, err := http.NewRequest(http.MethodPut,
		server.URL+"/api/v1/missions/ranked-messages/ranked-intro.v1/acknowledgement", nil)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()

	// Assert
	require.Equal(t, http.StatusUnauthorized, response.StatusCode)
	assert.Empty(t, writer.acked)
}
