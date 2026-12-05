package dynamodb_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// TEST-INF-MCF-020-001: once approval commits, a rejection computed from a
// pre-approval snapshot must conflict without changing contract or ledger.
func TestContractStore_RejectionCannotOverwriteCommittedApproval(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t5-reject-after-approve")
	seedActiveSeason(t, client, table, "season-1")
	pendingStoreFixture(t, store)
	approvalSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	rejectionSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	credits, err := approvalSnapshot.Approve()
	require.NoError(t, err)
	require.NoError(t, store.SaveApproved(approvalSnapshot, credits))
	require.NoError(t, rejectionSnapshot.Reject())

	// Act
	err = store.SaveRejected(rejectionSnapshot)

	// Assert
	require.ErrorIs(t, err, domain.ErrContractNotPendingValidation)
	stored, err := store.Get("contract-1")
	require.NoError(t, err)
	require.Equal(t, domain.ContractCompleted, stored.State)
	ledger := missiondynamo.NewMeritLedgerStore(client, table)
	require.Equal(t, 300, ledger.TotalFor("season-1", "BOUNTY_HUNTING", domain.TrackIndividual, "player-1"))
}

// TEST-INF-MCF-020-002: once rejection commits, an approval computed from a
// pre-rejection snapshot must conflict without reviving the contract or credits.
func TestContractStore_ApprovalCannotOverwriteCommittedRejection(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t5-approve-after-reject")
	seedActiveSeason(t, client, table, "season-1")
	pendingStoreFixture(t, store)
	approvalSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	rejectionSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, rejectionSnapshot.Reject())
	require.NoError(t, store.SaveRejected(rejectionSnapshot))
	credits, err := approvalSnapshot.Approve()
	require.NoError(t, err)

	// Act
	err = store.SaveApproved(approvalSnapshot, credits)

	// Assert
	require.ErrorIs(t, err, domain.ErrContractNotPendingValidation)
	stored, err := store.Get("contract-1")
	require.NoError(t, err)
	require.Equal(t, domain.ContractDisqualified, stored.State)
	ledger := missiondynamo.NewMeritLedgerStore(client, table)
	require.Zero(t, ledger.TotalFor("season-1", "BOUNTY_HUNTING", domain.TrackIndividual, "player-1"))
}

// TEST-INF-MCF-020-004: an exact retry of the same committed approval remains
// the exactly-once duplicate signal rather than a stale-verdict conflict.
func TestContractStore_ExactApprovalRetryIsDuplicate(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t5-exact-approval-retry")
	seedActiveSeason(t, client, table, "season-1")
	pendingStoreFixture(t, store)
	approvalSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	credits, err := approvalSnapshot.Approve()
	require.NoError(t, err)
	require.NoError(t, store.SaveApproved(approvalSnapshot, credits))

	// Act
	err = store.SaveApproved(approvalSnapshot, credits)

	// Assert
	require.ErrorIs(t, err, domain.ErrDuplicateConfirmation)
	stored, err := store.Get("contract-1")
	require.NoError(t, err)
	require.Equal(t, domain.ContractCompleted, stored.State)
	ledger := missiondynamo.NewMeritLedgerStore(client, table)
	require.Equal(t, 300, ledger.TotalFor("season-1", "BOUNTY_HUNTING", domain.TrackIndividual, "player-1"))
}

// TEST-INF-MCF-020-005: stale non-terminal and terminal aggregate writes cannot
// erase a committed terminal verdict.
func TestContractStore_StaleWritesCannotRegressCommittedVerdict(t *testing.T) {
	store, client, table := chg0053Fixture(t, "t5-terminal-state-fence")
	seedActiveSeason(t, client, table, "season-1")
	pendingStoreFixture(t, store)
	verdictSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	stalePending, err := store.Get("contract-1")
	require.NoError(t, err)
	staleAbandon, err := store.Get("contract-1")
	require.NoError(t, err)
	credits, err := verdictSnapshot.Approve()
	require.NoError(t, err)
	require.NoError(t, store.SaveApproved(verdictSnapshot, credits))

	require.Error(t, store.Save(stalePending))
	require.NoError(t, staleAbandon.Abandon(caller(t, "player-1")))
	require.Error(t, store.Save(staleAbandon))

	stored, err := store.Get("contract-1")
	require.NoError(t, err)
	require.Equal(t, domain.ContractCompleted, stored.State)
	ledger := missiondynamo.NewMeritLedgerStore(client, table)
	require.Equal(t, 300, ledger.TotalFor("season-1", "BOUNTY_HUNTING", domain.TrackIndividual, "player-1"))
}
