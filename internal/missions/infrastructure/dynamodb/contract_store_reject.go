package dynamodb

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// SaveRejected commits a disqualification verdict only while the stored
// contract is still pending review. The write is atomic with the terminal
// active-slot and reservation releases; it never writes ledger credits.
func (s *ContractStore) SaveRejected(contract *domain.MissionContract) error {
	if contract.State != domain.ContractDisqualified {
		return fmt.Errorf("rejection requires a disqualified candidate, got %s", contract.State)
	}
	ctx := context.Background()
	names := map[string]string{"#state": "State"}
	values := map[string]types.AttributeValue{
		":pending_validation": &types.AttributeValueMemberS{Value: string(domain.ContractPendingValidation)},
	}
	condition := "attribute_exists(PK) AND #state = :pending_validation AND " + departedSetMatch(contract.Departures(), names, values) + " AND " + disputeSetMatch(contract.Disputes(), names, values) + " AND " + revisionMatch(contract.Revision(), names, values)
	items := []types.TransactWriteItem{{Put: &types.Put{
		TableName:                 aws.String(s.tableName),
		Item:                      contractItem(contract),
		ConditionExpression:       aws.String(condition),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	}}}
	items = append(items, rosterReleaseTx(contract, s.tableName)...)
	items = append(items, reservationReleaseTx(contract, s.tableName, contract.ActiveMembers())...)

	if _, err := s.client.Client().TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: items}); err != nil {
		if conditionalCheckFailedAt(err, 0) {
			stored, getErr := s.get(contract.ContractID, true)
			if getErr != nil {
				return domain.ErrContractNotPendingValidation
			}
			return verdictFenceConflict(contract, stored)
		}
		return fmt.Errorf("failed to save rejection: %w", err)
	}
	contract.RestoreRevision(contract.Revision() + 1)
	return nil
}
