package dynamodb

import (
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// departedSetMatch returns the shared write fence fragment: the stored
// Departed list must equal exactly expected (order-independent size plus a
// contains per member). A missing Departed attribute is tolerated only when
// expected is empty — which also lets an absent row pass for the legacy
// create path, while a candidate with departed members can never create one.
// Placeholders are added to names/values in the same step they are referenced.
func departedSetMatch(expected []string, names map[string]string, values map[string]types.AttributeValue) string {
	names["#departed"] = "Departed"
	values[":departedCount"] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", len(expected))}
	if len(expected) == 0 {
		return "(attribute_not_exists(#departed) OR size(#departed) = :departedCount)"
	}
	condition := "size(#departed) = :departedCount"
	for i, member := range expected {
		key := fmt.Sprintf(":departed%d", i)
		condition += fmt.Sprintf(" AND contains(#departed, %s)", key)
		values[key] = &types.AttributeValueMemberS{Value: member}
	}
	return "(" + condition + ")"
}

// disputeSetMatch returns the optimistic fence protecting dispute entries
// from stale whole-aggregate writes. The stored Disputes list must equal
// exactly expected (order-independent size plus a contains per member), so a
// candidate computed before any dispute mutation conflicts instead of erasing
// committed dispute truth. This also fences rows written before focused dispute
// writes existed because it compares the dispute entries themselves.
func disputeSetMatch(expected []domain.Dispute, names map[string]string, values map[string]types.AttributeValue) string {
	names["#disputes"] = "Disputes"
	values[":disputesCount"] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", len(expected))}
	if len(expected) == 0 {
		return "(attribute_not_exists(#disputes) OR size(#disputes) = :disputesCount)"
	}
	condition := "size(#disputes) = :disputesCount"
	for i, dispute := range expected {
		key := fmt.Sprintf(":dispute%d", i)
		condition += fmt.Sprintf(" AND contains(#disputes, %s)", key)
		values[key] = disputeToAttribute(dispute)
	}
	return "(" + condition + ")"
}

// revisionMatch returns the optimistic fence on the contract revision: the
// stored Revision must equal the revision the candidate was loaded with (a
// missing attribute is tolerated only for rows written before revisions
// existed — the first post-deploy write on such a row is the documented
// residual window). Placeholders are added to names/values in the same step
// they are referenced.
func revisionMatch(expected uint64, names map[string]string, values map[string]types.AttributeValue) string {
	names["#revision"] = "Revision"
	values[":revision"] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", expected)}
	return "(attribute_not_exists(#revision) OR #revision = :revision)"
}

// wholeContractCondition composes the shared optimistic fence every
// whole-aggregate contract write must satisfy: the departed set, the dispute
// set, and the contract revision the candidate was loaded with.
func wholeContractCondition(contract *domain.MissionContract, names map[string]string, values map[string]types.AttributeValue) string {
	return departedSetMatch(contract.Departures(), names, values) + " AND " +
		disputeSetMatch(contract.Disputes(), names, values) + " AND " +
		revisionMatch(contract.Revision(), names, values)
}

// conditionalCheckFailedAt reports whether the transaction cancellation at
// index is a conditional failure. Indices include every item in the exact
// transaction order, including prepended condition checks.
func conditionalCheckFailedAt(err error, index int) bool {
	return conditionalCheckFailedInRange(err, index, index+1)
}

// conditionalCheckFailedInRange reports whether any cancellation reason in
// [start, end) is a conditional failure — used to separate the season,
// write, and marker-check regions of a credit-bearing transaction.
func conditionalCheckFailedInRange(err error, start, end int) bool {
	var canceled *types.TransactionCanceledException
	if !errors.As(err, &canceled) {
		return false
	}
	for i := start; i < end && i < len(canceled.CancellationReasons); i++ {
		if aws.ToString(canceled.CancellationReasons[i].Code) == "ConditionalCheckFailed" {
			return true
		}
	}
	return false
}
