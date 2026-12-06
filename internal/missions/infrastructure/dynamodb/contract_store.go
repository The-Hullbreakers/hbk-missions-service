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
