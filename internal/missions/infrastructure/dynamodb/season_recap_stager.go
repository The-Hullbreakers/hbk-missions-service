package dynamodb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// ErrSeasonRecapConflict reports that a recap row is already staged under
// the same player identity with different content. Recap rows are
// immutable: a divergent replay is surfaced, never overwritten.
var ErrSeasonRecapConflict = errors.New("staged season recap conflicts with previously staged content")

// SeasonRecapStager persists each player's published recap placement as an
// independent immutable item under the locked attempt. Writes are bounded
// parallel conditional puts — one row per write — so the staged set is not
// bounded by the transaction item limit and large seasons do not multiply
// the finalize latency by participant count. Rows stay invisible until the
// recap commit writes the by-season ready marker.
type SeasonRecapStager struct {
	client    *DynamoDBClient
	tableName string
}

// NewSeasonRecapStager creates the adapter implementing
// application.SeasonRecapStager.
func NewSeasonRecapStager(client *DynamoDBClient, tableName string) *SeasonRecapStager {
	return &SeasonRecapStager{client: client, tableName: tableName}
}

// StageRecap writes one row per standing. Rank is the 1-based position;
// Merits and Participants come from the projection. Row order is irrelevant
// because every row is immutable and independently keyed, so a small worker
// pool bounds the write fan-out without changing the stored snapshot.
func (s *SeasonRecapStager) StageRecap(attempt domain.AdjudicationAttempt, standings []domain.Standing) error {
	valid, err := domain.NewAdjudicationAttempt(attempt.SeasonID, attempt.Cutoff)
	if err != nil || valid.ID != attempt.ID {
		return domain.ErrAdjudicationAttemptInvalid
	}
	for _, standing := range standings {
		if standing.RecipientID == "" || standing.SeasonID != attempt.SeasonID {
			return domain.ErrStagedFactSetInvalid
		}
	}
	if len(standings) == 0 {
		return nil
	}

	type recapJob struct {
		playerID string
		rank     int
		merits   int
	}
	const maxWorkers = 8
	workers := min(maxWorkers, len(standings))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	jobs := make(chan recapJob)
	var wg sync.WaitGroup
	var once sync.Once
	var firstErr error

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if ctx.Err() != nil {
					return
				}
				if err := s.stageOne(ctx, attempt, job.playerID, job.rank, job.merits, len(standings)); err != nil {
					once.Do(func() {
						firstErr = fmt.Errorf("failed to stage season recap for %s: %w", job.playerID, err)
						cancel()
					})
					return
				}
			}
		}()
	}

feed:
	for i, standing := range standings {
		job := recapJob{playerID: standing.RecipientID, rank: i + 1, merits: standing.Total}
		select {
		case jobs <- job:
		case <-ctx.Done():
			break feed
		}
	}
	close(jobs)
	wg.Wait()
	return firstErr
}

func (s *SeasonRecapStager) stageOne(ctx context.Context, attempt domain.AdjudicationAttempt, playerID string, rank, merits, participants int) error {
	cutoffKey := recapCutoffKey(attempt.Cutoff)
	item := map[string]types.AttributeValue{
		"PK":           &types.AttributeValueMemberS{Value: recapPartition(attempt.SeasonID)},
		"SK":           &types.AttributeValueMemberS{Value: recapPlacementSK(attempt.ID, cutoffKey, playerID)},
		"SeasonID":     &types.AttributeValueMemberS{Value: attempt.SeasonID},
		"AttemptID":    &types.AttributeValueMemberS{Value: attempt.ID},
		"Cutoff":       &types.AttributeValueMemberS{Value: cutoffKey},
		"PlayerID":     &types.AttributeValueMemberS{Value: playerID},
		"Rank":         &types.AttributeValueMemberN{Value: strconv.Itoa(rank)},
		"Merits":       &types.AttributeValueMemberN{Value: strconv.Itoa(merits)},
		"Participants": &types.AttributeValueMemberN{Value: strconv.Itoa(participants)},
	}
	_, err := s.client.Client().PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(s.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(PK)"),
	})
	if err == nil {
		return nil
	}
	var cond *types.ConditionalCheckFailedException
	if !errors.As(err, &cond) {
		return fmt.Errorf("failed to stage season recap: %w", err)
	}
	return s.replay(ctx, item, rank, merits, participants)
}

// replay reconciles a conditional failure: an identical stored row is a
// no-op; a missing or divergent one is a conflict, never an overwrite.
func (s *SeasonRecapStager) replay(ctx context.Context, item map[string]types.AttributeValue, rank, merits, participants int) error {
	result, readErr := s.client.Client().GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(s.tableName),
		Key: map[string]types.AttributeValue{
			"PK": item["PK"],
			"SK": item["SK"],
		},
		ConsistentRead: aws.Bool(true),
	})
	if readErr != nil {
		return fmt.Errorf("failed to read staged season recap: %w", readErr)
	}
	if result.Item == nil {
		return ErrSeasonRecapConflict
	}
	stored := result.Item
	if getInt(stored, "Rank") != rank ||
		getInt(stored, "Merits") != merits ||
		getInt(stored, "Participants") != participants ||
		getString(stored, "Cutoff") != getString(item, "Cutoff") {
		return ErrSeasonRecapConflict
	}
	return nil
}
