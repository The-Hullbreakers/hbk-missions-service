package dynamodb_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// bug0081MediaContract builds an IN_PROGRESS contract carrying one
// media-backed staged credit — the shape evidence retraction operates on.
func bug0081MediaContract(t *testing.T, contractID string) (*domain.MissionContract, domain.MediaURI) {
	t.Helper()
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContract(contractID, offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("objective-1", "objective-1", "", "BOUNTY_HUNTING", 100, 0, 0),
	})
	require.NoError(t, err)
	contract.Terms = terms
	require.NoError(t, contract.Start(caller(t, "player-1")))
	media, err := domain.NewMediaURI("evidence/"+contractID+"/abc-123", contractID)
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-1", media, domain.NewSeason("season-1", domain.SeasonStateActive))
	require.NoError(t, err)
	return contract, media
}

// TEST-INF-MCF-019-001: a submit snapshot taken before a committed removal
// must conflict on save — the stale write can never resurrect the removed
// flag or drop the durable retraction record.
func TestContractStore_StaleSubmitSaveConflictsWithCommittedRemoval(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t81-rev-submit")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	require.NoError(t, store.Save(contract))
	stale, err := store.Get("contract-1")
	require.NoError(t, err)

	live, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, live.RemoveEvidence(media))
	require.NoError(t, store.SaveEvidenceRemoval(live))

	// Act — the stale snapshot still shows live media and submits.
	require.NoError(t, stale.Submit(caller(t, "player-1")))
	err = store.Save(stale)

	// Assert
	require.ErrorIs(t, err, domain.ErrContractWriteConflict)
	stored, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	require.Equal(t, domain.ContractInProgress, stored.State)
	for _, credit := range stored.PendingCredits() {
		if credit.MediaURI == media {
			require.True(t, credit.Removed, "stale submit must not resurrect the removed flag")
		}
	}
	require.Contains(t, stored.RetractedEvidence(), string(media))
}

// TEST-INF-MCF-019-002: a confirm snapshot taken before a committed removal
// conflicts the same way — the stale write cannot stage a second credit over
// the retraction.
func TestContractStore_StaleConfirmSaveConflictsWithCommittedRemoval(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t81-rev-confirm")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	require.NoError(t, store.Save(contract))
	stale, err := store.Get("contract-1")
	require.NoError(t, err)

	live, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, live.RemoveEvidence(media))
	require.NoError(t, store.SaveEvidenceRemoval(live))

	// Act — the stale snapshot confirms a second unit, then saves.
	media2, err := domain.NewMediaURI("evidence/contract-1/def-456", "contract-1")
	require.NoError(t, err)
	_, err = stale.ConfirmWithMedia("objective-1", "unit-2", media2, domain.NewSeason("season-1", domain.SeasonStateActive))
	require.NoError(t, err)
	err = store.Save(stale)

	// Assert
	require.ErrorIs(t, err, domain.ErrContractWriteConflict)
	stored, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	credits := stored.PendingCredits()
	require.Len(t, credits, 1, "the stale second confirmation must not persist")
	require.Equal(t, media, credits[0].MediaURI)
	require.True(t, credits[0].Removed)
}
