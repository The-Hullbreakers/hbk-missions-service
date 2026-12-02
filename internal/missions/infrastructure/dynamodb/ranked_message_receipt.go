package dynamodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

func ackPartition(playerID string) string { return "RANKED_ACK#" + playerID }

// Acknowledge conditionally puts the caller's receipt bound to player +
// message ID. ConditionalCheckFailed means the receipt already exists —
// a repeat acknowledgement is success. Receipts carry no TTL.
func (s *RankedMessageStore) Acknowledge(ctx context.Context, playerID, messageID string) error {
	_, err := s.client.Client().PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(s.tableName),
		Item: map[string]types.AttributeValue{
			"PK":             &types.AttributeValueMemberS{Value: ackPartition(playerID)},
			"SK":             &types.AttributeValueMemberS{Value: messageID},
			"PlayerID":       &types.AttributeValueMemberS{Value: playerID},
			"MessageID":      &types.AttributeValueMemberS{Value: messageID},
			"AcknowledgedAt": &types.AttributeValueMemberS{Value: time.Now().UTC().Format(time.RFC3339Nano)},
		},
		ConditionExpression: aws.String("attribute_not_exists(PK)"),
	})
	if err == nil {
		return nil
	}
	var cond *types.ConditionalCheckFailedException
	if errors.As(err, &cond) {
		return nil
	}
	return fmt.Errorf("failed to acknowledge ranked message: %w", err)
}
