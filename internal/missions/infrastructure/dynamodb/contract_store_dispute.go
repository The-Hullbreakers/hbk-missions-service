package dynamodb

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// SaveNewDispute atomically appends only the new dispute entry and writes a
// uniqueness tombstone for its deterministic identity. The update never
// rewrites contract state, credits, roster data, or other disputes, so a stale
// read cannot erase a committed verdict or moderator resolution.
func (s *ContractStore) SaveNewDispute(contract *domain.MissionContract, disputeID string) error {
	ctx := context.Background()
	var dispute domain.Dispute
	for _, candidate := range contract.Disputes() {
		if candidate.DisputeID == disputeID {
			dispute = candidate
		}
	}
	if dispute.DisputeID == "" {
		return fmt.Errorf("new dispute %s is not on the contract", disputeID)
	}

	names := map[string]string{"#disputes": "Disputes"}
	values := map[string]types.AttributeValue{}
	condition := "attribute_exists(PK) AND " + departedSetMatch(contract.Departures(), names, values)
	element := disputeToAttribute(dispute)
	condition += " AND (attribute_not_exists(#disputes) OR NOT contains(#disputes, :dispute_element))"
	values[":dispute_element"] = element
	values[":new_dispute"] = &types.AttributeValueMemberL{Value: []types.AttributeValue{element}}
	values[":empty_disputes"] = &types.AttributeValueMemberL{Value: []types.AttributeValue{}}
	items := []types.TransactWriteItem{
		{Update: &types.Update{
			TableName: aws.String(s.tableName),
			Key: map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: "CONTRACT"},
				"SK": &types.AttributeValueMemberS{Value: contract.ContractID},
			},
			UpdateExpression:          aws.String("SET #disputes = list_append(if_not_exists(#disputes, :empty_disputes), :new_dispute)"),
			ConditionExpression:       aws.String(condition),
			ExpressionAttributeNames:  names,
			ExpressionAttributeValues: values,
		}},
		{Put: &types.Put{
			TableName: aws.String(s.tableName),
			Item: map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: "DISPUTE_GUARD"},
				"SK": &types.AttributeValueMemberS{Value: disputeID},
			},
			ConditionExpression: aws.String("attribute_not_exists(PK) AND attribute_not_exists(SK)"),
		}},
	}

	if _, err := s.client.Client().TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: items}); err != nil {
		if conditionalCheckFailedAt(err, 1) {
			return domain.ErrDisputeAlreadyExists
		}
		return fmt.Errorf("failed to save new dispute: %w", err)
	}
	return nil
}
