//go:build integration

package http_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
	preview "github.com/hbk/hbk-missions-service/tests/integration/testsupport/preview"
)

type previewClock struct{ now time.Time }

func (c previewClock) Now() time.Time { return c.now }

func TestMidSeasonPreviewCalendar(t *testing.T) {
	endpoint := os.Getenv("PREVIEW_TEST_DYNAMODB_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires an isolated DynamoDB Local preview fixture")
	}
	preview.RequireLoopbackEndpoint(t, endpoint)
	runSeasonPreviewJourney(t, endpoint, "hbk-missions-preview-mid-season", true)
	t.Run("no-rollover-after-break", func(t *testing.T) {
		db, err := missiondynamo.NewDynamoDBClient(context.Background(), "us-east-1", endpoint)
		require.NoError(t, err)
		store := missiondynamo.NewSeasonStore(db, "hbk-missions-preview-mid-season")
		season, err := store.Get("preview-mid-season")
		require.NoError(t, err)
		require.Nil(t, season.Schedule)
		scheduler := application.NewSeasonScheduler(store, previewClock{season.StartsAt.Add(29 * 24 * time.Hour)}, nil, nil, nil, nil)
		require.NoError(t, scheduler.Tick())
		seasons, err := store.List(domain.SeasonStatusFilterAll)
		require.NoError(t, err)
		require.Equal(t, []domain.Season{season}, seasons)
		require.Equal(t, domain.SeasonStateActive, season.State)
	})
}
