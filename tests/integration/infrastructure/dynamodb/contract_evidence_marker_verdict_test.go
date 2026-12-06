package dynamodb_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-INF-MCF-028-006: a stranded retraction marker on a removed credit's
// URI must not block staging writes — removed media is never re-attached,
// so only live references keep their atomic marker guard.
func TestContractStore_StrandedMarkerDoesNotBlockSubmitOrReplace(t *testing.T) {
	// Arrange — two credits share upload A, a third carries independent B.
	store, client, table := chg0053Fixture(t, "t82-stranded-marker")
	seedActiveSeason(t, client, table, "season-1")
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("objective-1", "objective-1", "", "BOUNTY_HUNTING", 100, 0, 0),
	})
	require.NoError(t, err)
	contract.Terms = terms
	require.NoError(t, contract.Start(caller(t, "player-1")))
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	shared, err := domain.NewMediaURI("evidence/contract-1/shared-a", "contract-1")
	require.NoError(t, err)
	independent, err := domain.NewMediaURI("evidence/contract-1/independent-b", "contract-1")
	require.NoError(t, err)
	for _, unit := range []string{"unit-1", "unit-2"} {
		_, err = contract.ConfirmWithMedia("objective-1", unit, shared, season)
		require.NoError(t, err)
	}
	_, err = contract.ConfirmWithMedia("objective-1", "unit-3", independent, season)
	require.NoError(t, err)
	require.NoError(t, store.Save(contract))

	// A stale unstaged delete leaves its tombstone behind; the staged
	// removal then flags both credits without being able to withdraw it.
	require.NoError(t, store.MarkRetracted(shared))
	live, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, live.RemoveEvidence(shared))
	require.NoError(t, store.SaveEvidenceRemoval(live))

	// Act — replace one removed attachment with fresh media, then submit.
	fresh, err := domain.NewMediaURI("evidence/contract-1/fresh-c", "contract-1")
	require.NoError(t, err)
	current, err := store.Get("contract-1")
	require.NoError(t, err)
	_, err = current.ReplaceEvidence("objective-1", "unit-1", fresh)
	require.NoError(t, err)
	require.NoError(t, store.Save(current))

	current, err = store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, current.Submit(caller(t, "player-1")))
	err = store.Save(current)

	// Assert — both writes commit; the contract reaches review.
	require.NoError(t, err)
	stored, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	require.Equal(t, domain.ContractPendingValidation, stored.State)
}

// TEST-INF-MCF-028-007: when one transaction is cancelled on both a
// write-range condition and a retraction marker, the write-range signal —
// here the stale-revision conflict — must surface, not the evidence error.
func TestContractStore_WriteConflictOutranksStrandedMarker(t *testing.T) {
	// Arrange — live contract, then a stale snapshot plus a tombstone on
	// the media its pending credit still references.
	store, client, table := chg0053Fixture(t, "t82-error-separation")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	require.NoError(t, store.Save(contract))

	stale, err := store.Get("contract-1")
	require.NoError(t, err)
	live, err := store.Get("contract-1")
	require.NoError(t, err)
	second, err := domain.NewMediaURI("evidence/contract-1/second", "contract-1")
	require.NoError(t, err)
	_, err = live.ConfirmWithMedia("objective-1", "unit-2", second, domain.NewSeason("season-1", domain.SeasonStateActive))
	require.NoError(t, err)
	require.NoError(t, store.Save(live))

	require.NoError(t, store.MarkRetracted(media))

	// Act — the stale snapshot still references the tombstoned media and
	// carries the pre-confirmation revision.
	err = store.Save(stale)

	// Assert — the revision fence reports the write conflict.
	require.ErrorIs(t, err, domain.ErrContractWriteConflict)
}
