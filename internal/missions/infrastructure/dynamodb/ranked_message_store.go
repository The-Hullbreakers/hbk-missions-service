package dynamodb

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
)

// RankedMessageStore reads the published season recap and the caller's
// acknowledgement receipts. Every read is a strongly consistent point read
// or the single newest-first limit-1 query on the recap order partition —
// never a scan, never live standings.
type RankedMessageStore struct {
	client    *DynamoDBClient
	tableName string
}

// NewRankedMessageStore creates the adapter implementing
// application.RankedMessageReader and application.RankedMessageWriter.
func NewRankedMessageStore(client *DynamoDBClient, tableName string) *RankedMessageStore {
	return &RankedMessageStore{client: client, tableName: tableName}
}

// LatestRecapSeason returns the season ID of the newest published recap by
// adjudication cutoff, or "" when none exists.
func (s *RankedMessageStore) LatestRecapSeason(ctx context.Context) (string, error) {
	result, err := s.client.Client().Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(s.tableName),
		KeyConditionExpression: aws.String("PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: recapOrderPartition()},
		},
		ScanIndexForward: aws.Bool(false),
		Limit:            aws.Int32(1),
		ConsistentRead:   aws.Bool(true),
	})
	if err != nil {
		return "", fmt.Errorf("failed to read latest recap: %w", err)
	}
	if len(result.Items) == 0 {
		return "", nil
	}
	return getString(result.Items[0], "SeasonID"), nil
}

// PublishedRecapPlacement resolves the by-season ready marker to its exact
// attempt, then point-reads the caller's staged placement row. It returns
// nil when the season has no published recap or the caller holds no
// placement — staged-but-uncommitted rows are never exposed.
func (s *RankedMessageStore) PublishedRecapPlacement(ctx context.Context, seasonID, playerID string) (*application.SeasonRecapPlacement, error) {
	marker, err := s.client.Client().GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(s.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: recapMarkerPartition()},
			"SK": &types.AttributeValueMemberS{Value: seasonID},
		},
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to read recap marker: %w", err)
	}
	if marker.Item == nil {
		return nil, nil
	}
	attemptID := getString(marker.Item, "AttemptID")
	cutoffKey := getString(marker.Item, "Cutoff")
	cutoff, parseErr := time.Parse(time.RFC3339Nano, cutoffKey)
	if attemptID == "" || parseErr != nil || cutoff.IsZero() {
		return nil, fmt.Errorf("invalid recap marker for season %s", seasonID)
	}

	row, err := s.client.Client().GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(s.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: recapPartition(seasonID)},
			"SK": &types.AttributeValueMemberS{Value: recapPlacementSK(attemptID, cutoffKey, playerID)},
		},
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to read recap placement: %w", err)
	}
	if row.Item == nil {
		return nil, nil
	}
	if getString(row.Item, "AttemptID") != attemptID ||
		!getTime(row.Item, "Cutoff").Equal(cutoff) ||
		getString(row.Item, "SeasonID") != seasonID ||
		getString(row.Item, "PlayerID") != playerID {
		return nil, fmt.Errorf("recap placement mismatch for season %s", seasonID)
	}
	return &application.SeasonRecapPlacement{
		Rank:         getInt(row.Item, "Rank"),
		Merits:       getInt(row.Item, "Merits"),
		Participants: getInt(row.Item, "Participants"),
	}, nil
}

// Acknowledged reports whether the caller already acknowledged the message.
func (s *RankedMessageStore) Acknowledged(ctx context.Context, playerID, messageID string) (bool, error) {
	result, err := s.client.Client().GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(s.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: ackPartition(playerID)},
			"SK": &types.AttributeValueMemberS{Value: messageID},
		},
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return false, fmt.Errorf("failed to read acknowledgement: %w", err)
	}
	return result.Item != nil, nil
}
