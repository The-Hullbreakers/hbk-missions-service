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

type recipientLeaderboardsStub struct{}

func (recipientLeaderboardsStub) ListStandings(_, _ string, _ domain.Track, _ int) ([]domain.Standing, error) {
	return nil, nil
}

func TestRecipientStandingHandler_WithoutSessionFailsClosed(t *testing.T) {
	// Arrange
	handler := missionhttp.RecipientStandingHandler(
		application.NewGetRecipientStandingHandler(overallSeasonsStub{}, overallCreditsStub{}, recipientLeaderboardsStub{}))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/missions/seasons/season-1/standings/recipients/kai", nil)
	recorder := httptest.NewRecorder()

	// Act
	handler(recorder, request)

	// Assert
	require.Equal(t, http.StatusUnauthorized, recorder.Code)
}
