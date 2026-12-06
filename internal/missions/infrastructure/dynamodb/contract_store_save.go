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

// Save persists a contract. Terminal states also release the contract id from
// each roster member's active set so the acceptance limit frees the slot, and
// release each still-active member's definition reservation — a departed
// member's reservation is never touched because it may belong to a newer
// attempt. Every contract put is fenced on the stored departed set, dispute
// set, and revision matching the candidate's: a snapshot written before a
// committed mutation conflicts instead of overwriting it
// (REG-0053-04, REG-0081-03).
func (s *ContractStore) Save(contract *domain.MissionContract) error {
	ctx := context.Background()

	names := map[string]string{}
	values := map[string]types.AttributeValue{}
	condition := wholeContractCondition(contract, names, values)

	if !contract.State.IsTerminal() {
		names["#state"] = "State"
		values[":stored_accepted"] = &types.AttributeValueMemberS{Value: string(domain.ContractAccepted)}
		values[":stored_in_progress"] = &types.AttributeValueMemberS{Value: string(domain.ContractInProgress)}
		condition += " AND (attribute_not_exists(PK) OR #state = :stored_accepted OR #state = :stored_in_progress)"
		put := contractPutTx(s.tableName, contract, condition, names, values)
		items := []types.TransactWriteItem{put}
		if contract.State == domain.ContractPendingValidation {
			items = append(items, rosterReleaseTx(contract, s.tableName)...)
		}
		if len(contract.PendingCredits()) > 0 {
			return s.commitCreditBearing(ctx, contract, items)
		}
		if len(items) > 1 {
			return s.commitContractTx(ctx, contract, items, 0)
		}
		return s.commitContractPut(ctx, contract, condition, names, values)
	}

	names["#state"] = "State"
	values[":stored_accepted"] = &types.AttributeValueMemberS{Value: string(domain.ContractAccepted)}
	values[":stored_in_progress"] = &types.AttributeValueMemberS{Value: string(domain.ContractInProgress)}
	values[":stored_pending_validation"] = &types.AttributeValueMemberS{Value: string(domain.ContractPendingValidation)}
	condition += " AND (attribute_not_exists(PK) OR #state = :stored_accepted OR #state = :stored_in_progress OR #state = :stored_pending_validation)"
	items := []types.TransactWriteItem{
		contractPutTx(s.tableName, contract, condition, names, values),
	}
	items = append(items, rosterReleaseTx(contract, s.tableName)...)
	items = append(items, reservationReleaseTx(contract, s.tableName, contract.ActiveMembers())...)
	if len(contract.PendingCredits()) > 0 {
		return s.commitCreditBearing(ctx, contract, items)
	}
	return s.commitContractTx(ctx, contract, items, 0)
}

// contractPutTx builds the conditional whole-aggregate put shared by every
// contract write path.
func contractPutTx(tableName string, contract *domain.MissionContract, condition string,
	names map[string]string, values map[string]types.AttributeValue) types.TransactWriteItem {
	return types.TransactWriteItem{Put: &types.Put{
		TableName:                 aws.String(tableName),
		Item:                      contractItem(contract),
		ConditionExpression:       aws.String(condition),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	}}
}

// commitCreditBearing routes the write through the season + retraction-marker
// transaction; a conditional failure on the contract put — at transaction
// index 1 behind the prepended season check — maps to the write-conflict
// sentinel the evidence handlers reload on.
func (s *ContractStore) commitCreditBearing(ctx context.Context, contract *domain.MissionContract, items []types.TransactWriteItem) error {
	if err := s.saveCreditBearing(ctx, contract, items); err != nil {
		if conditionalCheckFailedAt(err, 1) {
			return domain.ErrContractWriteConflict
		}
		return err
	}
	contract.RestoreRevision(contract.Revision() + 1)
	return nil
}

// commitContractTx runs a contract transaction and maps a conditional failure
// on the contract put (at putIndex) to the write-conflict sentinel; on
// success the writer's local revision advances with the committed write.
func (s *ContractStore) commitContractTx(ctx context.Context, contract *domain.MissionContract,
	items []types.TransactWriteItem, putIndex int) error {
	_, err := s.client.Client().TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: items})
	if err != nil {
		if conditionalCheckFailedAt(err, putIndex) {
			return domain.ErrContractWriteConflict
		}
		return fmt.Errorf("failed to save contract: %w", err)
	}
	contract.RestoreRevision(contract.Revision() + 1)
	return nil
}

// commitContractPut is the single-item variant of commitContractTx for the
// non-terminal write that carries no companion updates.
func (s *ContractStore) commitContractPut(ctx context.Context, contract *domain.MissionContract,
	condition string, names map[string]string, values map[string]types.AttributeValue) error {
	_, err := s.client.Client().PutItem(ctx, &dynamodb.PutItemInput{
		TableName:                 aws.String(s.tableName),
		Item:                      contractItem(contract),
		ConditionExpression:       aws.String(condition),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	})
	if err != nil {
		var conditional *types.ConditionalCheckFailedException
		if errors.As(err, &conditional) {
			return domain.ErrContractWriteConflict
		}
		return fmt.Errorf("failed to save contract: %w", err)
	}
	contract.RestoreRevision(contract.Revision() + 1)
	return nil
}
