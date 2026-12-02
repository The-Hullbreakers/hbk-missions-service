package dynamodb

import (
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// CommitWithRecap extends the guarded finalization transaction with the
// published season recap: a by-season ready marker resolving the exact
// attempt, and a newest-order index row ordered by adjudication cutoff.
// Both puts are conditional creates inside the same constant-size
// transaction — no per-player rows are added, so commit size never grows
// with participant count.
func (c *FinalizationCommitter) CommitWithRecap(season domain.Season, attempt domain.AdjudicationAttempt, facts []domain.PlacementFact) error {
	items, err := c.finalizationItems(season, attempt, facts)
	if err != nil {
		return err
	}
	items = append(items,
		types.TransactWriteItem{Put: &types.Put{
			TableName: aws.String(c.tableName),
			Item: map[string]types.AttributeValue{
				"PK":        &types.AttributeValueMemberS{Value: recapMarkerPartition()},
				"SK":        &types.AttributeValueMemberS{Value: season.SeasonID},
				"SeasonID":  &types.AttributeValueMemberS{Value: season.SeasonID},
				"AttemptID": &types.AttributeValueMemberS{Value: attempt.ID},
				"Cutoff":    &types.AttributeValueMemberS{Value: attempt.Cutoff.UTC().Format(time.RFC3339Nano)},
				"Status":    &types.AttributeValueMemberS{Value: "READY"},
			},
			ConditionExpression: aws.String("attribute_not_exists(PK)"),
		}},
		types.TransactWriteItem{Put: &types.Put{
			TableName: aws.String(c.tableName),
			Item: map[string]types.AttributeValue{
				"PK":        &types.AttributeValueMemberS{Value: recapOrderPartition()},
				"SK":        &types.AttributeValueMemberS{Value: recapOrderSortKey(attempt.Cutoff, season.SeasonID, attempt.ID)},
				"SeasonID":  &types.AttributeValueMemberS{Value: season.SeasonID},
				"AttemptID": &types.AttributeValueMemberS{Value: attempt.ID},
				"Cutoff":    &types.AttributeValueMemberS{Value: attempt.Cutoff.UTC().Format(time.RFC3339Nano)},
			},
			ConditionExpression: aws.String("attribute_not_exists(PK)"),
		}},
	)
	return c.transact(items)
}
