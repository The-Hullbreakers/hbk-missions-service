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

// SaveResolvedDispute atomically updates only the targeted dispute entry. The
// write never rewrites the surrounding contract aggregate, so a resolution
// computed before another committed contract mutation cannot erase that mutation.
func (s *ContractStore) SaveResolvedDispute(contract *domain.MissionContract, disputeID, resolvedBy string) error {
	ctx := context.Background()
	for attempt := 0; attempt < 2; attempt++ {
		index, err := s.disputeIndex(ctx, contract.ContractID, disputeID)
		if err != nil {
			return err
		}
		path := fmt.Sprintf("#disputes[%d]", index)
		_, err = s.client.Client().UpdateItem(ctx, &dynamodb.UpdateItemInput{
			TableName: aws.String(s.tableName),
			Key: map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: "CONTRACT"},
				"SK": &types.AttributeValueMemberS{Value: contract.ContractID},
			},
			UpdateExpression:    aws.String(fmt.Sprintf("SET %s.#state = :resolved, %s.#resolved_by = :resolved_by", path, path)),
			ConditionExpression: aws.String(fmt.Sprintf("%s.#dispute_id = :dispute_id AND %s.#state = :open", path, path)),
			ExpressionAttributeNames: map[string]string{
				"#disputes":    "Disputes",
				"#dispute_id":  "DisputeID",
				"#state":       "State",
				"#resolved_by": "ResolvedBy",
			},
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":dispute_id":  &types.AttributeValueMemberS{Value: disputeID},
				":open":        &types.AttributeValueMemberS{Value: string(domain.DisputeOpen)},
				":resolved":    &types.AttributeValueMemberS{Value: string(domain.DisputeResolved)},
				":resolved_by": &types.AttributeValueMemberS{Value: resolvedBy},
			},
		})
		if err == nil {
			return nil
		}
		var conditional *types.ConditionalCheckFailedException
		if !errors.As(err, &conditional) {
			return fmt.Errorf("failed to resolve dispute: %w", err)
		}
	}
	return domain.ErrDisputeStateInvalid
}

func (s *ContractStore) disputeIndex(ctx context.Context, contractID, disputeID string) (int, error) {
	stored, err := s.client.Client().GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(s.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "CONTRACT"},
			"SK": &types.AttributeValueMemberS{Value: contractID},
		},
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return -1, fmt.Errorf("failed to read dispute contract: %w", err)
	}
	list, ok := stored.Item["Disputes"].(*types.AttributeValueMemberL)
	if !ok {
		return -1, domain.ErrDisputeNotFound
	}
	for i, member := range list.Value {
		m, ok := member.(*types.AttributeValueMemberM)
		if ok && getString(m.Value, "DisputeID") == disputeID {
			return i, nil
		}
	}
	return -1, domain.ErrDisputeNotFound
}
