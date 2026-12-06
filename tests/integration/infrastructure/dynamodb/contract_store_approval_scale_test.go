package dynamodb_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	missiondynamo "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/dynamodb"
)

// bug0082SoloEvidenceContract builds an IN_PROGRESS solo contract carrying
// count staged credits with distinct media references — the maximum-scale
// fulfillment shape the documented bounty mission allows.
func bug0082SoloEvidenceContract(t *testing.T, contractID string, count int) *domain.MissionContract {
	t.Helper()
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContract(contractID, offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("objective-1", "objective-1", "", "BOUNTY_HUNTING", 100, 0, 0),
	})
	require.NoError(t, err)
	contract.Terms = terms
	require.NoError(t, contract.Start(caller(t, "player-1")))
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	for i := 0; i < count; i++ {
		unit := fmt.Sprintf("unit-%02d", i)
		media, err := domain.NewMediaURI("evidence/"+contractID+"/"+unit, contractID)
		require.NoError(t, err)
		_, err = contract.ConfirmWithMedia("objective-1", unit, media, season)
		require.NoError(t, err)
	}
	return contract
}

// TEST-INF-MCF-028-005: approval attaches no new evidence, so the
// per-object retraction-marker checks must not ride the approval
// transaction — 49 distinct solo uploads would otherwise exceed the
// DynamoDB 100-action limit and leave the contract pending forever.
func TestContractStore_SaveApprovedCommits49DistinctEvidenceCredits(t *testing.T) {
	// Arrange — pending contract with 49 staged credits, distinct media each.
	store, client, table := chg0053Fixture(t, "t82-approve-49")
	seedActiveSeason(t, client, table, "season-1")
	contract := bug0082SoloEvidenceContract(t, "contract-1", 49)
	require.NoError(t, contract.Submit(caller(t, "player-1")))
	require.NoError(t, store.Save(contract))

	pending, err := store.Get("contract-1")
	require.NoError(t, err)
	credits, err := pending.Approve()
	require.NoError(t, err)
	require.Len(t, credits, 49)

	// Act
	err = store.SaveApproved(pending, credits)

	// Assert — the verdict commits; every staged credit reaches the ledger.
	require.NoError(t, err)
	stored, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	require.Equal(t, domain.ContractCompleted, stored.State)
	ledger := missiondynamo.NewMeritLedgerStore(client, table)
	require.Equal(t, 49*100, ledger.TotalFor("season-1", "BOUNTY_HUNTING", domain.TrackIndividual, "player-1"))
}
