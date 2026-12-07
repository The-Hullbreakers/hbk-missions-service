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

// SaveEvidenceRemoval persists a flag-only evidence retraction through one
// focused UpdateItem: pending credits, the durable retraction set, the
// attached-evidence manifest (the retracted URI is dropped from it), and
// the revision advance — never lifecycle state, roster, terms, or any other
// attribute. The condition re-checks the in-progress state, the departed and
// dispute sets the caller saw, and the contract revision, so a stale or
// raced snapshot conflicts instead of overwriting. Because no merit or
// standing attribute changes, the write deliberately bypasses the season
// adjudication fence and stays available after season finalization.
func (s *ContractStore) SaveEvidenceRemoval(contract *domain.MissionContract) error {
	ctx := context.Background()

	names := map[string]string{"#state": "State"}
	values := map[string]types.AttributeValue{
		":in_progress":  &types.AttributeValueMemberS{Value: string(domain.ContractInProgress)},
		":credits":      pendingCreditsToAttribute(contract.PendingCredits()),
		":retracted":    stringSliceToAttribute(contract.RetractedEvidence()),
		":evidence":     evidenceMediaToAttribute(contract.AttachedEvidence()),
		":new_revision": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", contract.Revision()+1)},
	}
	condition := "attribute_exists(PK) AND #state = :in_progress AND " +
		departedSetMatch(contract.Departures(), names, values) + " AND " +
		disputeSetMatch(contract.Disputes(), names, values) + " AND " +
		revisionMatch(contract.Revision(), names, values)

	_, err := s.client.Client().UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(s.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "CONTRACT"},
			"SK": &types.AttributeValueMemberS{Value: contract.ContractID},
		},
		UpdateExpression:          aws.String("SET PendingCredits = :credits, RetractedEvidence = :retracted, EvidenceMedia = :evidence, #revision = :new_revision"),
		ConditionExpression:       aws.String(condition),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	})
	if err != nil {
		var conditional *types.ConditionalCheckFailedException
		if errors.As(err, &conditional) {
			return domain.ErrContractWriteConflict
		}
		return fmt.Errorf("failed to save evidence removal: %w", err)
	}
	contract.RestoreRevision(contract.Revision() + 1)
	return nil
}

// MarkRetracted writes the durable per-object retraction tombstone before an
// unstaged blob delete. The marker is an idempotent put: a repeated removal
// of the same object simply rewrites it.
func (s *ContractStore) MarkRetracted(uri domain.MediaURI) error {
	ctx := context.Background()
	if _, err := s.client.Client().PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(s.tableName),
		Item:      evidenceObjectItem(uri),
	}); err != nil {
		return fmt.Errorf("failed to mark evidence retracted: %w", err)
	}
	return nil
}

// WithdrawRetracted removes the tombstone when a consistent re-read proves a
// pending credit owns the object — the staged-removal path owns flagged
// media, so the marker must not block its legitimate staging writes.
func (s *ContractStore) WithdrawRetracted(uri domain.MediaURI) error {
	ctx := context.Background()
	if _, err := s.client.Client().DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(s.tableName),
		Key:       evidenceObjectKey(string(uri)),
	}); err != nil {
		return fmt.Errorf("failed to withdraw evidence retraction: %w", err)
	}
	return nil
}

// evidenceObjectKey identifies the per-object retraction tombstone item.
func evidenceObjectKey(uri string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: "EVIDENCE_OBJECT"},
		"SK": &types.AttributeValueMemberS{Value: uri},
	}
}

func evidenceObjectItem(uri domain.MediaURI) map[string]types.AttributeValue {
	return evidenceObjectKey(string(uri))
}

// retractionMarkerChecks returns one ConditionCheck per distinct media
// reference carried by a live pending credit: the write conflicts
// atomically when an unstaged-deletion tombstone already exists for the
// object, so a confirmation can never commit over a deleted blob. Removed
// credits are skipped — their media is already retracted and can never be
// re-attached, so a stranded tombstone on such a URI must not block
// unrelated staging writes.
func retractionMarkerChecks(tableName string, credits []domain.MeritCredit) []types.TransactWriteItem {
	seen := map[string]bool{}
	var checks []types.TransactWriteItem
	for _, credit := range credits {
		if credit.Removed {
			continue
		}
		uri := string(credit.MediaURI)
		if uri == "" || seen[uri] {
			continue
		}
		seen[uri] = true
		checks = append(checks, types.TransactWriteItem{ConditionCheck: &types.ConditionCheck{
			TableName:           aws.String(tableName),
			Key:                 evidenceObjectKey(uri),
			ConditionExpression: aws.String("attribute_not_exists(PK)"),
		}})
	}
	return checks
}
