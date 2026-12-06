package dynamodb

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// saveCreditBearing checks the season lock and the per-object retraction
// markers in the same transaction as the contract write. A read followed by
// a separate put would admit a raced lock or a raced unstaged deletion.
// Marker checks are appended after the writes so the contract put keeps its
// established cancellation index for callers' conflict mapping.
func (s *ContractStore) saveCreditBearing(ctx context.Context, contract *domain.MissionContract, writes []types.TransactWriteItem) error {
	return s.saveFenced(ctx, contract, writes, true)
}

// saveAdjudicated persists an adjudication verdict. Approval materializes
// already-staged credits and attaches no new evidence, so the per-object
// marker checks are omitted: they would only consume transaction slots and
// overflow DynamoDB's 100-action limit at maximum fulfillment scale. The
// season and revision fences still apply.
func (s *ContractStore) saveAdjudicated(ctx context.Context, contract *domain.MissionContract, writes []types.TransactWriteItem) error {
	return s.saveFenced(ctx, contract, writes, false)
}

// saveFenced runs the season-fenced transaction and classifies cancellation
// by region: the season check first, then any write-range conditional
// failure returned raw so callers map contract-put conflicts and duplicate
// credits from the original item positions, then marker-check failures as
// the evidence error. Write-range failures therefore always outrank a
// simultaneous marker failure instead of being masked by it.
func (s *ContractStore) saveFenced(ctx context.Context, contract *domain.MissionContract, writes []types.TransactWriteItem, checkMarkers bool) error {
	items := append([]types.TransactWriteItem{seasonUnlockedCheck(s.tableName, contract.SeasonID)}, writes...)
	markerStart := len(items)
	if checkMarkers {
		items = append(items, retractionMarkerChecks(s.tableName, contract.PendingCredits())...)
	}
	_, err := s.client.Client().TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: items,
	})
	if err == nil {
		return nil
	}
	if seasonLockCheckFailed(err) {
		return adjudicationFenceError(ctx, s.client, s.tableName, contract.SeasonID, true)
	}
	if conditionalCheckFailedInRange(err, 1, markerStart) {
		return fmt.Errorf("failed to save fenced contract write: %w", err)
	}
	if checkMarkers && conditionalCheckFailedInRange(err, markerStart, len(items)) {
		return domain.ErrEvidenceMediaInvalid
	}
	return fmt.Errorf("failed to save fenced contract write: %w", err)
}

func seasonUnlockedCheck(tableName, seasonID string) types.TransactWriteItem {
	return types.TransactWriteItem{ConditionCheck: &types.ConditionCheck{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: seasonPartition()},
			"SK": &types.AttributeValueMemberS{Value: seasonID},
		},
		ConditionExpression:      aws.String("attribute_exists(PK) AND attribute_not_exists(AdjudicationLock) AND (#state = :active OR #state = :freezing)"),
		ExpressionAttributeNames: map[string]string{"#state": "State"},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":active":   &types.AttributeValueMemberS{Value: string(domain.SeasonStateActive)},
			":freezing": &types.AttributeValueMemberS{Value: string(domain.SeasonStateFreezing)},
		},
	}}
}

func seasonAcceptingCheck(tableName, seasonID string) types.TransactWriteItem {
	return types.TransactWriteItem{ConditionCheck: &types.ConditionCheck{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: seasonPartition()},
			"SK": &types.AttributeValueMemberS{Value: seasonID},
		},
		ConditionExpression:      aws.String("attribute_exists(PK) AND attribute_not_exists(AdjudicationLock) AND #state = :active"),
		ExpressionAttributeNames: map[string]string{"#state": "State"},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":active": &types.AttributeValueMemberS{Value: string(domain.SeasonStateActive)},
		},
	}}
}

func seasonLockCheckFailed(err error) bool {
	var canceled *types.TransactionCanceledException
	return errors.As(err, &canceled) && len(canceled.CancellationReasons) > 0 &&
		aws.ToString(canceled.CancellationReasons[0].Code) == "ConditionalCheckFailed"
}

func adjudicationFenceError(ctx context.Context, client *DynamoDBClient, tableName, seasonID string, allowFreezing bool) error {
	result, err := client.Client().GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: seasonPartition()},
			"SK": &types.AttributeValueMemberS{Value: seasonID},
		},
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return fmt.Errorf("failed to inspect rejected season lock: %w", err)
	}
	if result.Item == nil {
		return domain.ErrSeasonNotFound
	}
	if _, locked := result.Item["AdjudicationLock"]; locked {
		return domain.ErrSeasonAdjudicating
	}
	if state := getString(result.Item, "State"); state != string(domain.SeasonStateActive) &&
		(!allowFreezing || state != string(domain.SeasonStateFreezing)) {
		return domain.ErrSeasonNotActive
	}
	return fmt.Errorf("failed to reconcile rejected season lock: %w", domain.ErrInvalidSeasonStateTransition)
}

// duplicateOnConditionalFail maps only cancellation in the credit-item
// range to the exactly-once signal, never the preceding season guard.
func duplicateOnConditionalFail(err error, creditStart, creditEnd int) error {
	if err == nil {
		return nil
	}
	if conditionalCheckFailedInRange(err, creditStart, creditEnd) {
		return domain.ErrDuplicateConfirmation
	}
	return nil
}
