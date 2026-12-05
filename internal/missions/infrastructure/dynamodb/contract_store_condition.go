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

// conditionalCheckFailedAt reports whether the transaction cancellation at
// index is a conditional failure. Indices include every item in the exact
// transaction order, including prepended condition checks.
func conditionalCheckFailedAt(err error, index int) bool {
	var canceled *types.TransactionCanceledException
	if !errors.As(err, &canceled) || index >= len(canceled.CancellationReasons) {
		return false
	}
	return aws.ToString(canceled.CancellationReasons[index].Code) == "ConditionalCheckFailed"
}
