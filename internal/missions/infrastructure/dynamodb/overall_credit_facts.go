package dynamodb

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// OverallCreditsStore reads the facts for the individual season-wide ranking.
type OverallCreditsStore struct {
	client    *DynamoDBClient
	tableName string
}

func NewOverallCreditsReader(client *DynamoDBClient, tableName string) *OverallCreditsStore {
	return &OverallCreditsStore{client: client, tableName: tableName}
}

func (s *OverallCreditsStore) ListOverallCredits(seasonID string) ([]domain.MeritCredit, map[string]bool, error) {
	ctx := context.Background()
	credits := make([]domain.MeritCredit, 0)
	var startKey map[string]types.AttributeValue
	for {
		page, err := s.client.Client().Query(ctx, &dynamodb.QueryInput{
			TableName:                aws.String(s.tableName),
			KeyConditionExpression:   aws.String("PK = :pk"),
			FilterExpression:         aws.String("#season = :season AND #track = :track"),
			ProjectionExpression:     aws.String("#season, Category, #track, RecipientID, Amount, ContractID, ObjectiveID"),
			ExpressionAttributeNames: map[string]string{"#season": "SeasonID", "#track": "Track"},
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":pk":     &types.AttributeValueMemberS{Value: "MERIT_CREDIT"},
				":season": &types.AttributeValueMemberS{Value: seasonID},
				":track":  &types.AttributeValueMemberS{Value: string(domain.TrackIndividual)},
			},
			ExclusiveStartKey: startKey,
			ConsistentRead:    aws.Bool(true),
		})
		if err != nil {
			return nil, nil, fmt.Errorf("failed to read overall credits: %w", err)
		}
		for _, item := range page.Items {
			number, ok := item["Amount"].(*types.AttributeValueMemberN)
			if !ok {
				return nil, nil, fmt.Errorf("invalid overall credit amount")
			}
			amount, err := strconv.Atoi(number.Value)
			if err != nil {
				return nil, nil, fmt.Errorf("invalid overall credit amount: %w", err)
			}
			credit := domain.MeritCredit{
				SeasonID:    getString(item, "SeasonID"),
				Category:    getString(item, "Category"),
				Track:       domain.TrackIndividual,
				RecipientID: getString(item, "RecipientID"),
				Amount:      amount,
				ContractID:  getString(item, "ContractID"),
				ObjectiveID: getString(item, "ObjectiveID"),
			}
			if credit.SeasonID != seasonID || credit.Category == "" || credit.RecipientID == "" || credit.ContractID == "" || credit.ObjectiveID == "" {
				return nil, nil, fmt.Errorf("invalid overall credit facts")
			}
			credits = append(credits, credit)
		}
		if len(page.LastEvaluatedKey) == 0 {
			break
		}
		startKey = page.LastEvaluatedKey
	}
	completed, err := s.loadCompletedContracts(ctx, credits)
	if err != nil {
		return nil, nil, err
	}
	return credits, completed, nil
}

// loadCompletedContracts reads terminal contract state in deterministic
// 100-key batches instead of one round trip per credited contract. Retry of
// unprocessed keys is bounded; a partial batch is never treated as complete.
func (s *OverallCreditsStore) loadCompletedContracts(ctx context.Context, credits []domain.MeritCredit) (map[string]bool, error) {
	seen := make(map[string]struct{})
	ids := make([]string, 0, len(credits))
	for _, credit := range credits {
		if _, ok := seen[credit.ContractID]; ok {
			continue
		}
		seen[credit.ContractID] = struct{}{}
		ids = append(ids, credit.ContractID)
	}
	sort.Strings(ids)
	completed := make(map[string]bool)
	for start := 0; start < len(ids); start += 100 {
		end := start + 100
		if end > len(ids) {
			end = len(ids)
		}
		keys := make([]map[string]types.AttributeValue, 0, end-start)
		for _, id := range ids[start:end] {
			keys = append(keys, map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: "CONTRACT"},
				"SK": &types.AttributeValueMemberS{Value: id},
			})
		}
		for retry := 0; len(keys) > 0; retry++ {
			if retry == 5 {
				return nil, fmt.Errorf("failed to read overall contract states: unprocessed keys remain")
			}
			if retry > 0 {
				timer := time.NewTimer(time.Duration(retry) * 20 * time.Millisecond)
				select {
				case <-ctx.Done():
					timer.Stop()
					return nil, fmt.Errorf("failed to read overall contract states: %w", ctx.Err())
				case <-timer.C:
				}
			}
			result, err := s.client.Client().BatchGetItem(ctx, &dynamodb.BatchGetItemInput{
				RequestItems: map[string]types.KeysAndAttributes{
					s.tableName: {
						Keys:           keys,
						ConsistentRead: aws.Bool(true),
					},
				},
			})
			if err != nil {
				return nil, fmt.Errorf("failed to read overall contract states: %w", err)
			}
			for _, item := range result.Responses[s.tableName] {
				if domain.ContractState(getString(item, "State")) == domain.ContractCompleted {
					completed[getString(item, "SK")] = true
				}
			}
			keys = result.UnprocessedKeys[s.tableName].Keys
		}
	}
	return completed, nil
}
