package dynamodb_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-INF-MCF-019-001: persisting PENDING_VALIDATION releases roster active
// slots in the same write while the definition reservation continues to block
// retaking the submitted mission.
func TestContractStore_SubmitReleasesActiveSlotsAndKeepsDefinitionReservation(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t6-submit-release")
	seedActiveSeason(t, client, table, "season-1")
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("objective-1", "objective-1", "", "BOUNTY_HUNTING", 100, 0, 0),
	})
	require.NoError(t, err)
	contract.Terms = terms
	member := caller(t, "player-1")
	require.NoError(t, contract.Start(member))
	media, err := domain.NewMediaURI("evidence/contract-1/unit-1", "contract-1")
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-1", media, domain.NewSeason("season-1", domain.SeasonStateActive))
	require.NoError(t, err)
	require.NoError(t, store.Save(contract))
	seedActiveSlot(t, client, table, "player-1", "contract-1")
	seedReservation(t, client, table, "player-1", "offer-1", "contract-1")
	submitter := application.NewSubmitContractHandler(store, store)

	// Act
	err = submitter.Handle(member, "contract-1")

	// Assert
	require.NoError(t, err)
	stored, err := store.Get("contract-1")
	require.NoError(t, err)
	require.Equal(t, domain.ContractPendingValidation, stored.State)
	require.Zero(t, activeSetSize(t, client, table, "player-1"), "submit must free the active-contract slot")
	require.Equal(t, "contract-1", reservationOwner(t, client, table, "player-1", "offer-1"),
		"the definition reservation stays held while review is pending")
}

// TEST-INF-MCF-019-002: a stale pre-submit aggregate write cannot regress a
// pending-review contract back to IN_PROGRESS after its slots were released.
func TestContractStore_StaleInProgressWriteCannotRegressPendingReview(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t6-submit-state-fence")
	seedActiveSeason(t, client, table, "season-1")
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("objective-1", "objective-1", "", "BOUNTY_HUNTING", 100, 0, 0),
	})
	require.NoError(t, err)
	contract.Terms = terms
	member := caller(t, "player-1")
	require.NoError(t, contract.Start(member))
	media, err := domain.NewMediaURI("evidence/contract-1/unit-1", "contract-1")
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-1", media, domain.NewSeason("season-1", domain.SeasonStateActive))
	require.NoError(t, err)
	require.NoError(t, store.Save(contract))
	staleSnapshot, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, contract.Submit(member))
	require.NoError(t, store.Save(contract))

	// Act
	err = store.Save(staleSnapshot)

	// Assert
	require.Error(t, err)
	stored, getErr := store.Get("contract-1")
	require.NoError(t, getErr)
	require.Equal(t, domain.ContractPendingValidation, stored.State)
}
