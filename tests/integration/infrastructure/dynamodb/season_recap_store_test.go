package dynamodb_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

func recapTableFixture(t *testing.T) (*missiondynamo.DynamoDBClient, string) {
	t.Helper()
	ctx := context.Background()
	client, err := missiondynamo.NewDynamoDBClient(ctx, "us-east-1", dynamodbTestEndpoint())
	require.NoError(t, err)
	table := fmt.Sprintf("hbk-chg0070-recap-%s-%d", t.Name(), time.Now().UnixNano())
	require.NoError(t, client.CreateMissionsTable(ctx, table))
	return client, table
}

func recapAttempt(t *testing.T, seasonID string, cutoff time.Time) domain.AdjudicationAttempt {
	t.Helper()
	attempt, err := domain.NewAdjudicationAttempt(seasonID, cutoff)
	require.NoError(t, err)
	return attempt
}

// recapSK mirrors the adapter's staged-row sort key for direct fixture writes.
func recapSK(attempt domain.AdjudicationAttempt, playerID string) string {
	return attempt.ID + "#" + attempt.Cutoff.UTC().Format(time.RFC3339Nano) + "#" + playerID
}

func recapStandings(seasonID string) []domain.Standing {
	return []domain.Standing{
		{SeasonID: seasonID, Track: domain.TrackIndividual, RecipientID: "kai", Total: 200, CompletedMissions: 1, UniqueObjectives: 1},
		{SeasonID: seasonID, Track: domain.TrackIndividual, RecipientID: "mira", Total: 200, CompletedMissions: 0, UniqueObjectives: 2},
		{SeasonID: seasonID, Track: domain.TrackIndividual, RecipientID: "lena", Total: 150, CompletedMissions: 0, UniqueObjectives: 1},
	}
}

func TestSeasonRecap_StagedRowsStayHiddenUntilCommit(t *testing.T) {
	// Arrange — rows staged under an attempt but no recap commit ran.
	client, table := recapTableFixture(t)
	ctx := context.Background()
	attempt := recapAttempt(t, "season-1", time.Date(2026, 10, 21, 12, 0, 0, 0, time.UTC))
	stager := missiondynamo.NewSeasonRecapStager(client, table)
	reader := missiondynamo.NewRankedMessageStore(client, table)
	require.NoError(t, stager.StageRecap(attempt, recapStandings("season-1")))

	// Act + Assert — nothing is published without the committed marker.
	latest, err := reader.LatestRecapSeason(ctx)
	require.NoError(t, err)
	assert.Empty(t, latest)
	placement, err := reader.PublishedRecapPlacement(ctx, "season-1", "kai")
	require.NoError(t, err)
	assert.Nil(t, placement, "staged-but-uncommitted rows must not be exposed")
}

func TestSeasonRecap_DuplicateStageIsNoOpAndMismatchConflicts(t *testing.T) {
	// Arrange
	client, table := recapTableFixture(t)
	attempt := recapAttempt(t, "season-1", time.Date(2026, 10, 21, 12, 0, 0, 0, time.UTC))
	stager := missiondynamo.NewSeasonRecapStager(client, table)
	standings := recapStandings("season-1")
	require.NoError(t, stager.StageRecap(attempt, standings))

	// Act — identical replay is a no-op.
	err := stager.StageRecap(attempt, standings)

	// Assert
	require.NoError(t, err, "identical re-stage under the same attempt must succeed")

	// Act — divergent content under the same identity conflicts.
	divergent := recapStandings("season-1")
	divergent[0].Total = 999
	err = stager.StageRecap(attempt, divergent)

	// Assert
	require.ErrorIs(t, err, missiondynamo.ErrSeasonRecapConflict)
}

func TestSeasonRecap_MismatchedAttemptIsNotPublished(t *testing.T) {
	// Arrange — a row under the published attempt is corrupted after staging.
	client, table := recapTableFixture(t)
	ctx := context.Background()
	seasonID := "season-integrity"
	cutoff := time.Date(2026, 10, 21, 12, 0, 0, 0, time.UTC)
	published := recapAttempt(t, seasonID, cutoff)
	stager := missiondynamo.NewSeasonRecapStager(client, table)
	require.NoError(t, stager.StageRecap(published, recapStandings(seasonID)))
	_, err := client.Client().UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(table),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "RECAP#" + seasonID},
			"SK": &types.AttributeValueMemberS{Value: recapSK(published, "kai")},
		},
		UpdateExpression: aws.String("SET Cutoff = :wrong"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":wrong": &types.AttributeValueMemberS{Value: cutoff.Add(time.Second).Format(time.RFC3339Nano)},
		},
	})
	require.NoError(t, err)
	_, err = client.Client().PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(table),
		Item: map[string]types.AttributeValue{
			"PK":        &types.AttributeValueMemberS{Value: "SEASON_RECAP"},
			"SK":        &types.AttributeValueMemberS{Value: seasonID},
			"SeasonID":  &types.AttributeValueMemberS{Value: seasonID},
			"AttemptID": &types.AttributeValueMemberS{Value: published.ID},
			"Cutoff":    &types.AttributeValueMemberS{Value: cutoff.Format(time.RFC3339Nano)},
			"Status":    &types.AttributeValueMemberS{Value: "READY"},
		},
	})
	require.NoError(t, err)
	reader := missiondynamo.NewRankedMessageStore(client, table)

	// Act
	placement, err := reader.PublishedRecapPlacement(ctx, seasonID, "kai")

	// Assert — marker resolution is exact; a mismatched staged row is never served.
	require.Error(t, err)
	assert.Nil(t, placement)
}

func TestRankedMessages_AcknowledgementIsIdempotentAndPlayerBound(t *testing.T) {
	// Arrange
	client, table := recapTableFixture(t)
	ctx := context.Background()
	store := missiondynamo.NewRankedMessageStore(client, table)

	// Act — first and repeat acknowledgement both succeed.
	require.NoError(t, store.Acknowledge(ctx, "player-1", "ranked-intro.v1"))
	require.NoError(t, store.Acknowledge(ctx, "player-1", "ranked-intro.v1"))

	// Assert — strongly consistent reads observe the receipt; other players
	// and other message IDs stay unaffected.
	acked, err := store.Acknowledged(ctx, "player-1", "ranked-intro.v1")
	require.NoError(t, err)
	assert.True(t, acked)
	acked, err = store.Acknowledged(ctx, "player-2", "ranked-intro.v1")
	require.NoError(t, err)
	assert.False(t, acked, "receipts are bound to the authenticated player")
	acked, err = store.Acknowledged(ctx, "player-1", "season-recap:season-1")
	require.NoError(t, err)
	assert.False(t, acked)
}

func TestRankedMessages_EmptyReadsReturnZeroValues(t *testing.T) {
	// Arrange — fresh table, no recap and no receipts.
	client, table := recapTableFixture(t)
	ctx := context.Background()
	store := missiondynamo.NewRankedMessageStore(client, table)

	// Act + Assert
	latest, err := store.LatestRecapSeason(ctx)
	require.NoError(t, err)
	assert.Empty(t, latest)
	placement, err := store.PublishedRecapPlacement(ctx, "season-1", "player-1")
	require.NoError(t, err)
	assert.Nil(t, placement)
	acked, err := store.Acknowledged(ctx, "player-1", application.RankedIntroID)
	require.NoError(t, err)
	assert.False(t, acked)
}

func TestSeasonRecap_ReacquiredCutoffStagesUnderNewKey(t *testing.T) {
	// Arrange — a force-recovered lock re-mints a new cutoff under the same
	// deterministic attempt ID; rows staged by the abandoned attempt must
	// not conflict with the resumed attempt's rows.
	client, table := recapTableFixture(t)
	ctx := context.Background()
	seasonID := "season-recovered"
	abandoned := recapAttempt(t, seasonID, time.Date(2026, 10, 21, 12, 0, 0, 0, time.UTC))
	resumed := recapAttempt(t, seasonID, abandoned.Cutoff.Add(time.Hour))
	require.Equal(t, abandoned.ID, resumed.ID, "attempt ID is deterministic per season")
	stager := missiondynamo.NewSeasonRecapStager(client, table)
	require.NoError(t, stager.StageRecap(abandoned, recapStandings(seasonID)))

	// Act — the resumed attempt stages the same projection under its own key.
	err := stager.StageRecap(resumed, recapStandings(seasonID))

	// Assert — no conflict; both staged sets coexist under distinct keys.
	require.NoError(t, err)

	// Publish the resumed attempt's marker and resolve the placement.
	_, err = client.Client().PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(table),
		Item: map[string]types.AttributeValue{
			"PK":        &types.AttributeValueMemberS{Value: "SEASON_RECAP"},
			"SK":        &types.AttributeValueMemberS{Value: seasonID},
			"SeasonID":  &types.AttributeValueMemberS{Value: seasonID},
			"AttemptID": &types.AttributeValueMemberS{Value: resumed.ID},
			"Cutoff":    &types.AttributeValueMemberS{Value: resumed.Cutoff.UTC().Format(time.RFC3339Nano)},
			"Status":    &types.AttributeValueMemberS{Value: "READY"},
		},
	})
	require.NoError(t, err)
	reader := missiondynamo.NewRankedMessageStore(client, table)
	placement, err := reader.PublishedRecapPlacement(ctx, seasonID, "kai")
	require.NoError(t, err)
	require.NotNil(t, placement)
	assert.Equal(t, application.SeasonRecapPlacement{Rank: 1, Merits: 200, Participants: 3}, *placement)
}

func TestSeasonRecap_RejectsStandingsFromAnotherSeason(t *testing.T) {
	// Arrange — a misused port must not write rows bound to a foreign season.
	client, table := recapTableFixture(t)
	attempt := recapAttempt(t, "season-1", time.Date(2026, 10, 21, 12, 0, 0, 0, time.UTC))
	stager := missiondynamo.NewSeasonRecapStager(client, table)

	// Act
	err := stager.StageRecap(attempt, recapStandings("season-other"))

	// Assert
	require.ErrorIs(t, err, domain.ErrStagedFactSetInvalid)
}
