package dynamodb_test

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// evidenceObjectExists reports whether the per-object retraction tombstone
// item is present in the table.
func evidenceObjectExists(t *testing.T, client interface {
	Client() *dynamodb.Client
}, table, uri string) bool {
	t.Helper()
	out, err := client.Client().GetItem(t.Context(), &dynamodb.GetItemInput{
		TableName: aws.String(table),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "EVIDENCE_OBJECT"},
			"SK": &types.AttributeValueMemberS{Value: uri},
		},
		ConsistentRead: aws.Bool(true),
	})
	require.NoError(t, err)
	return out.Item != nil
}

// TEST-INF-MCF-028-002: a committed retraction tombstone blocks any
// credit-staging write atomically — a confirmation computed before the mark
// can never commit a live credit over an object being deleted.
func TestContractStore_RetractionMarkerBlocksStagingSave(t *testing.T) {
	// Arrange — contract snapshot whose pending credit references the URI,
	// plus a committed tombstone for that same object.
	store, client, table := chg0053Fixture(t, "t81-tombstone-block")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	require.NoError(t, store.Save(contract))

	stale, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, store.MarkRetracted(media))
	require.True(t, evidenceObjectExists(t, client, table, string(media)))

	// Act — the stale snapshot is otherwise valid; only the tombstone moved.
	err = store.Save(stale)

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	stored, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	for _, credit := range stored.PendingCredits() {
		require.False(t, credit.Removed, "the blocked write must not have applied")
	}
}

// TEST-INF-MCF-028-003: withdrawing the tombstone restores staging — the
// marker protocol leaves no permanent residue when staged media owns the
// object.
func TestContractStore_RetractionMarkerWithdrawRestoresStaging(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t81-tombstone-withdraw")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	require.NoError(t, store.Save(contract))

	stale, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, store.MarkRetracted(media))
	require.NoError(t, store.WithdrawRetracted(media))
	require.False(t, evidenceObjectExists(t, client, table, string(media)))

	// Act
	err = store.Save(stale)

	// Assert — with the marker gone the write succeeds normally.
	require.NoError(t, err)
}

// TEST-INF-MCF-028-004: marking is idempotent — repeated marks of the same
// object keep exactly one tombstone item.
func TestContractStore_MarkRetractedIsIdempotent(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t81-tombstone-idem")
	_, media := bug0081MediaContract(t, "contract-1")

	// Act
	require.NoError(t, store.MarkRetracted(media))
	require.NoError(t, store.MarkRetracted(media))

	// Assert
	require.True(t, evidenceObjectExists(t, client, table, string(media)))
}
