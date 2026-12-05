package dynamodb_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// TEST-INF-MCF-024-004: resolving from a snapshot taken before approval must
// update only the dispute entry, never restore the pre-verdict contract.
func TestContractStore_DisputeResolutionAfterVerdictPreservesCommittedVerdict(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t8-resolution-verdict-race")
	seedActiveSeason(t, client, table, "season-1")
	pendingStoreFixture(t, store)
	createSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	member := caller(t, "player-1")
	dispute, err := createSnapshot.RaiseDispute(member, "objective-1", "contested verdict")
	require.NoError(t, err)
	require.NoError(t, store.SaveNewDispute(createSnapshot, dispute.DisputeID))
	resolutionSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	verdictSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, resolutionSnapshot.ResolveDispute(dispute.DisputeID, "mod-1"))
	credits, err := verdictSnapshot.Approve()
	require.NoError(t, err)
	require.NoError(t, store.SaveApproved(verdictSnapshot, credits))

	// Act
	err = store.SaveResolvedDispute(resolutionSnapshot, dispute.DisputeID, "mod-1")

	// Assert
	require.NoError(t, err)
	stored, err := store.Get("contract-1")
	require.NoError(t, err)
	require.Equal(t, domain.ContractCompleted, stored.State)
	require.Len(t, stored.Disputes(), 1)
	require.Equal(t, domain.DisputeResolved, stored.Disputes()[0].State)
	require.Equal(t, "mod-1", stored.Disputes()[0].ResolvedBy)
	ledger := missiondynamo.NewMeritLedgerStore(client, table)
	require.Equal(t, 300, ledger.TotalFor("season-1", "BOUNTY_HUNTING", domain.TrackIndividual, "player-1"))
}

// TEST-INF-MCF-024-005: the resolution write itself is idempotency-safe; a
// repeated resolution conflicts instead of rewriting the entry.
func TestContractStore_DisputeResolutionRejectsSecondWrite(t *testing.T) {
	// Arrange
	store, _, _ := chg0053Fixture(t, "t8-resolution-twice")
	offer := domain.NewMissionOffer("offer-1", "BOUNTY", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("obj-a", "a", "", "BOUNTY", 10, 0, 0),
	})
	require.NoError(t, err)
	contract.Terms = terms
	require.NoError(t, store.Save(contract))
	member := caller(t, "player-1")
	dispute, err := contract.RaiseDispute(member, "obj-a", "contested")
	require.NoError(t, err)
	require.NoError(t, store.SaveNewDispute(contract, dispute.DisputeID))
	resolution, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, resolution.ResolveDispute(dispute.DisputeID, "mod-1"))
	require.NoError(t, store.SaveResolvedDispute(resolution, dispute.DisputeID, "mod-1"))

	// Act
	err = store.SaveResolvedDispute(resolution, dispute.DisputeID, "mod-2")

	// Assert
	require.ErrorIs(t, err, domain.ErrDisputeStateInvalid)
	stored, err := store.Get("contract-1")
	require.NoError(t, err)
	require.Equal(t, "mod-1", stored.Disputes()[0].ResolvedBy)
}
