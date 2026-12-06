package dynamodb

import (
	"context"
	"slices"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// SaveApproved commits the adjudicated contract state and every materialized
// merit credit in one DynamoDB transaction: the contract put, the roster
// active-set release, the still-active members' definition-reservation
// release, and one conditional credit put per staged credit.
// Exactly-once comes from the confirmation-id conditional put — a retried
// approval under a stale read surfaces the duplicate signal. The contract
// put requires the row to exist with the same departed set the adjudication
// saw, so a review started before a committed leave can neither overwrite
// the departure nor attach credits to a stale roster (REG-0053-05).
func (s *ContractStore) SaveApproved(contract *domain.MissionContract, credits []domain.MeritCredit) error {
	ctx := context.Background()

	names := map[string]string{"#state": "State"}
	values := map[string]types.AttributeValue{
		":pending_validation": &types.AttributeValueMemberS{Value: string(domain.ContractPendingValidation)},
	}
	condition := "attribute_exists(PK) AND #state = :pending_validation AND " + departedSetMatch(contract.Departures(), names, values) + " AND " + disputeSetMatch(contract.Disputes(), names, values) + " AND " + revisionMatch(contract.Revision(), names, values)
	items := []types.TransactWriteItem{
		{Put: &types.Put{
			TableName:                 aws.String(s.tableName),
			Item:                      contractItem(contract),
			ConditionExpression:       aws.String(condition),
			ExpressionAttributeNames:  names,
			ExpressionAttributeValues: values,
		}},
	}
	items = append(items, rosterReleaseTx(contract, s.tableName)...)
	items = append(items, reservationReleaseTx(contract, s.tableName, contract.ActiveMembers())...)
	creditStart := len(items)
	for _, credit := range credits {
		items = append(items, types.TransactWriteItem{Put: &types.Put{
			TableName:           aws.String(s.tableName),
			Item:                creditItem(credit),
			ConditionExpression: aws.String("attribute_not_exists(PK) AND attribute_not_exists(SK)"),
		}})
	}

	// Even a verdict that materializes zero new credits can complete the
	// contract, and completed-contract count is a standing tie-break input.
	// Approval therefore always carries the season adjudication fence — but
	// no marker checks: it attaches no new evidence.
	err := s.saveAdjudicated(ctx, contract, items)
	if conditionalCheckFailedAt(err, 1) {
		return s.approvalStateConflict(contract)
	}
	if dup := duplicateOnConditionalFail(err, creditStart+1, len(items)+1); dup != nil {
		return dup
	}
	if err != nil {
		return err
	}
	contract.RestoreRevision(contract.Revision() + 1)
	return nil
}

// approvalStateConflict preserves the existing exactly-once signal for a true
// retry of the same verdict, while any different or opposite verdict is a
// stale-review conflict because the stored row is no longer pending.
func (s *ContractStore) approvalStateConflict(contract *domain.MissionContract) error {
	stored, err := s.get(contract.ContractID, true)
	if err != nil {
		return domain.ErrContractNotPendingValidation
	}
	if stored.State == domain.ContractCompleted && slices.Equal(stored.RejectedUnits(), contract.RejectedUnits()) {
		return domain.ErrDuplicateConfirmation
	}
	return verdictFenceConflict(contract, stored)
}

// verdictFenceConflict distinguishes a verdict written against a non-pending
// contract from a pending contract whose departure/dispute fence moved after
// the reviewer read it.
func verdictFenceConflict(candidate, stored *domain.MissionContract) error {
	if stored.State != domain.ContractPendingValidation {
		return domain.ErrContractNotPendingValidation
	}
	return domain.ErrContractStateInvalid
}

// rosterReleaseTx removes the contract id from each roster member's active set;
// shared by every terminal-state write path.
func rosterReleaseTx(contract *domain.MissionContract, tableName string) []types.TransactWriteItem {
	items := make([]types.TransactWriteItem, 0, len(contract.Roster()))
	for _, playerID := range contract.Roster() {
		items = append(items, types.TransactWriteItem{Update: &types.Update{
			TableName:        aws.String(tableName),
			Key:              playerActiveKey(playerID),
			UpdateExpression: aws.String("DELETE contract_ids :cid"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":cid": &types.AttributeValueMemberSS{Value: []string{contract.ContractID}},
			},
		}})
	}
	return items
}
