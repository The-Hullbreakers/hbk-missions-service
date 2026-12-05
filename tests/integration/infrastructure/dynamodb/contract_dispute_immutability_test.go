package dynamodb_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// TEST-INF-MCF-024-001: a create computed before the first dispute cannot
// overwrite the resolution that later committed for the same dispute key.
func TestContractStore_StaleDisputeCreateCannotOverwriteResolution(t *testing.T) {
	// Arrange
	store, _, _ := chg0053Fixture(t, "t8-dispute-immutable")
	offer := domain.NewMissionOffer("offer-1", "BOUNTY", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("obj-a", "a", "", "BOUNTY", 10, 0, 0),
	})
	require.NoError(t, err)
	contract.Terms = terms
	require.NoError(t, store.Save(contract))
	staleBeforeCreate, err := store.Get("contract-1")
	require.NoError(t, err)
	createSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	member := caller(t, "player-1")
	dispute, err := createSnapshot.RaiseDispute(member, "obj-a", "first reason")
	require.NoError(t, err)
	require.NoError(t, store.SaveNewDispute(createSnapshot, dispute.DisputeID))
	resolveSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, resolveSnapshot.ResolveDispute(dispute.DisputeID, "mod-1"))
	require.NoError(t, store.SaveResolvedDispute(resolveSnapshot, dispute.DisputeID, "mod-1"))
	_, err = staleBeforeCreate.RaiseDispute(member, "obj-a", "replacement reason")
	require.NoError(t, err)

	// Act
	err = store.SaveNewDispute(staleBeforeCreate, dispute.DisputeID)

	// Assert
	require.ErrorIs(t, err, domain.ErrDisputeAlreadyExists)
	stored, err := store.Get("contract-1")
	require.NoError(t, err)
	disputes := stored.Disputes()
	require.Len(t, disputes, 1)
	require.Equal(t, domain.DisputeResolved, disputes[0].State)
	require.Equal(t, "mod-1", disputes[0].ResolvedBy)
	require.Equal(t, "first reason", disputes[0].Reason)
}

// TEST-INF-MCF-024-002: a dispute create read before approval may commit, but
// only as a new dispute entry; it must never restore the pre-verdict contract.
func TestContractStore_DisputeCreateAfterVerdictPreservesCommittedVerdict(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t8-dispute-verdict-race")
	seedActiveSeason(t, client, table, "season-1")
	pendingStoreFixture(t, store)
	disputeSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	verdictSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	member := caller(t, "player-1")
	dispute, err := disputeSnapshot.RaiseDispute(member, "objective-1", "contested verdict")
	require.NoError(t, err)
	credits, err := verdictSnapshot.Approve()
	require.NoError(t, err)
	require.NoError(t, store.SaveApproved(verdictSnapshot, credits))

	// Act
	err = store.SaveNewDispute(disputeSnapshot, dispute.DisputeID)

	// Assert
	require.NoError(t, err)
	stored, err := store.Get("contract-1")
	require.NoError(t, err)
	require.Equal(t, domain.ContractCompleted, stored.State)
	require.Len(t, stored.Disputes(), 1)
	require.Equal(t, dispute.DisputeID, stored.Disputes()[0].DisputeID)
	ledger := missiondynamo.NewMeritLedgerStore(client, table)
	require.Equal(t, 300, ledger.TotalFor("season-1", "BOUNTY_HUNTING", domain.TrackIndividual, "player-1"))
}

// TEST-INF-MCF-024-003: a create read before another dispute's resolution
// appends only the new entry and preserves the moderator's resolution.
func TestContractStore_DisputeCreatePreservesOtherResolvedDispute(t *testing.T) {
	// Arrange
	store, _, _ := chg0053Fixture(t, "t8-dispute-resolution-race")
	offer := domain.NewMissionOffer("offer-1", "BOUNTY", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("obj-a", "a", "", "BOUNTY", 10, 0, 0),
		domain.NewObjectiveNamed("obj-b", "b", "", "BOUNTY", 10, 0, 0),
	})
	require.NoError(t, err)
	contract.Terms = terms
	require.NoError(t, store.Save(contract))
	createSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	member := caller(t, "player-1")
	disputeA, err := createSnapshot.RaiseDispute(member, "obj-a", "first reason")
	require.NoError(t, err)
	require.NoError(t, store.SaveNewDispute(createSnapshot, disputeA.DisputeID))
	staleBeforeResolution, err := store.Get("contract-1")
	require.NoError(t, err)
	resolveSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, resolveSnapshot.ResolveDispute(disputeA.DisputeID, "mod-1"))
	require.NoError(t, store.SaveResolvedDispute(resolveSnapshot, disputeA.DisputeID, "mod-1"))
	disputeB, err := staleBeforeResolution.RaiseDispute(member, "obj-b", "second reason")
	require.NoError(t, err)

	// Act
	err = store.SaveNewDispute(staleBeforeResolution, disputeB.DisputeID)

	// Assert
	require.NoError(t, err)
	stored, err := store.Get("contract-1")
	require.NoError(t, err)
	disputes := stored.Disputes()
	require.Len(t, disputes, 2)
	byID := map[string]domain.Dispute{}
	for _, storedDispute := range disputes {
		byID[storedDispute.DisputeID] = storedDispute
	}
	require.Equal(t, domain.DisputeResolved, byID[disputeA.DisputeID].State)
	require.Equal(t, "mod-1", byID[disputeA.DisputeID].ResolvedBy)
	require.Equal(t, domain.DisputeOpen, byID[disputeB.DisputeID].State)
}

// TEST-INF-MCF-024-006: a verdict computed before a committed dispute cannot
// overwrite that dispute with a stale whole-contract snapshot.
func TestContractStore_StaleVerdictCannotEraseCommittedDispute(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t8-dispute-verdict-clobber")
	seedActiveSeason(t, client, table, "season-1")
	pendingStoreFixture(t, store)
	verdictSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	disputeSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	member := caller(t, "player-1")
	dispute, err := disputeSnapshot.RaiseDispute(member, "objective-1", "contested verdict")
	require.NoError(t, err)
	require.NoError(t, store.SaveNewDispute(disputeSnapshot, dispute.DisputeID))
	credits, err := verdictSnapshot.Approve()
	require.NoError(t, err)

	// Act
	err = store.SaveApproved(verdictSnapshot, credits)

	// Assert
	require.ErrorIs(t, err, domain.ErrContractStateInvalid)
	stored, getErr := store.Get("contract-1")
	require.NoError(t, getErr)
	require.Equal(t, domain.ContractPendingValidation, stored.State)
	require.Len(t, stored.Disputes(), 1)
	require.Equal(t, dispute.DisputeID, stored.Disputes()[0].DisputeID)
}

// TEST-INF-MCF-024-007: a generic aggregate write computed before a committed
// dispute cannot erase the dispute with a stale whole-contract snapshot.
func TestContractStore_StaleAggregateWriteCannotEraseCommittedDispute(t *testing.T) {
	// Arrange
	store, _, _ := chg0053Fixture(t, "t8-dispute-save-clobber")
	offer := domain.NewMissionOffer("offer-1", "BOUNTY", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("obj-a", "a", "", "BOUNTY", 10, 0, 0),
	})
	require.NoError(t, err)
	contract.Terms = terms
	require.NoError(t, store.Save(contract))
	staleSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	disputeSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	member := caller(t, "player-1")
	dispute, err := disputeSnapshot.RaiseDispute(member, "obj-a", "contested")
	require.NoError(t, err)
	require.NoError(t, store.SaveNewDispute(disputeSnapshot, dispute.DisputeID))

	// Act
	err = store.Save(staleSnapshot)

	// Assert
	require.Error(t, err)
	stored, getErr := store.Get("contract-1")
	require.NoError(t, getErr)
	require.Len(t, stored.Disputes(), 1)
	require.Equal(t, dispute.DisputeID, stored.Disputes()[0].DisputeID)
}
