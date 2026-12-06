package dynamodb

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// ContractStore loads and persists mission contracts.
type ContractStore struct {
	client    *DynamoDBClient
	tableName string
}

// NewContractStore creates a DynamoDB contract store.
func NewContractStore(client *DynamoDBClient, tableName string) *ContractStore {
	return &ContractStore{client: client, tableName: tableName}
}

// Get loads a contract by identity.
func (s *ContractStore) Get(contractID string) (*domain.MissionContract, error) {
	return s.get(contractID, false)
}

// GetConsistent loads a contract with a strongly consistent read — used by
// post-conflict re-checks where an eventually-consistent read could miss a
// just-committed state transition.
func (s *ContractStore) GetConsistent(contractID string) (*domain.MissionContract, error) {
	return s.get(contractID, true)
}

func (s *ContractStore) get(contractID string, consistent bool) (*domain.MissionContract, error) {
	ctx := context.Background()

	result, err := s.client.Client().GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(s.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "CONTRACT"},
			"SK": &types.AttributeValueMemberS{Value: contractID},
		},
		ConsistentRead: aws.Bool(consistent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get contract: %w", err)
	}
	if result.Item == nil {
		return nil, domain.ErrContractNil
	}

	return mapToContract(result.Item)
}

// Save persists a contract. Terminal states also release the contract id from
// each roster member's active set so the acceptance limit frees the slot, and
// release each still-active member's definition reservation — a departed
// member's reservation is never touched because it may belong to a newer
// attempt. Every contract put is fenced on the stored departed set matching
// the candidate's: a snapshot written before a committed departure conflicts
// instead of resurrecting the leaver (REG-0053-04).
func (s *ContractStore) Save(contract *domain.MissionContract) error {
	ctx := context.Background()

	names := map[string]string{}
	values := map[string]types.AttributeValue{}
	condition := departedSetMatch(contract.Departures(), names, values) + " AND " + disputeSetMatch(contract.Disputes(), names, values)

	if !contract.State.IsTerminal() {
		names["#state"] = "State"
		values[":stored_accepted"] = &types.AttributeValueMemberS{Value: string(domain.ContractAccepted)}
		values[":stored_in_progress"] = &types.AttributeValueMemberS{Value: string(domain.ContractInProgress)}
		condition += " AND (attribute_not_exists(PK) OR #state = :stored_accepted OR #state = :stored_in_progress)"
		put := types.TransactWriteItem{Put: &types.Put{
			TableName: aws.String(s.tableName), Item: contractItem(contract),
			ConditionExpression:      aws.String(condition),
			ExpressionAttributeNames: names, ExpressionAttributeValues: values,
		}}
		items := []types.TransactWriteItem{put}
		if contract.State == domain.ContractPendingValidation {
			items = append(items, rosterReleaseTx(contract, s.tableName)...)
		}
		if len(contract.PendingCredits()) > 0 {
			return s.saveCreditBearing(ctx, contract.SeasonID, items)
		}
		if len(items) > 1 {
			if _, err := s.client.Client().TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: items}); err != nil {
				return fmt.Errorf("failed to save contract: %w", err)
			}
			return nil
		}
		_, err := s.client.Client().PutItem(ctx, &dynamodb.PutItemInput{
			TableName:                 aws.String(s.tableName),
			Item:                      contractItem(contract),
			ConditionExpression:       aws.String(condition),
			ExpressionAttributeNames:  names,
			ExpressionAttributeValues: values,
		})
		if err != nil {
			return fmt.Errorf("failed to save contract: %w", err)
		}
		return nil
	}

	names["#state"] = "State"
	values[":stored_accepted"] = &types.AttributeValueMemberS{Value: string(domain.ContractAccepted)}
	values[":stored_in_progress"] = &types.AttributeValueMemberS{Value: string(domain.ContractInProgress)}
	values[":stored_pending_validation"] = &types.AttributeValueMemberS{Value: string(domain.ContractPendingValidation)}
	condition += " AND (attribute_not_exists(PK) OR #state = :stored_accepted OR #state = :stored_in_progress OR #state = :stored_pending_validation)"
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
	if len(contract.PendingCredits()) > 0 {
		return s.saveCreditBearing(ctx, contract.SeasonID, items)
	}
	if _, err := s.client.Client().TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: items}); err != nil {
		return fmt.Errorf("failed to save contract: %w", err)
	}
	return nil
}

// ListPendingReview lists every contract awaiting reviewer adjudication —
// the PENDING_VALIDATION set the review queue surfaces.
func (s *ContractStore) ListPendingReview() ([]domain.MissionContract, error) {
	contracts, err := s.listAll()
	if err != nil {
		return nil, err
	}

	pending := make([]domain.MissionContract, 0, len(contracts))
	for _, contract := range contracts {
		if contract.State == domain.ContractPendingValidation {
			pending = append(pending, contract)
		}
	}
	return pending, nil
}
