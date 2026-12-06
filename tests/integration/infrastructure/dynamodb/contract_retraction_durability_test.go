package dynamodb_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-INF-MCF-016-001: the durable retraction set survives adjudication —
// after approval drains pending credits into the ledger, the contract still
// reports the URI as retracted so no read path can reopen it.
func TestContractStore_RetractedEvidenceSurvivesVerdict(t *testing.T) {
	// Arrange — two units so the contract can still enter review after one
	// credit's media is retracted.
	store, client, table := chg0053Fixture(t, "t81-rev-verdict")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	media2, err := domain.NewMediaURI("evidence/contract-1/def-456", "contract-1")
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-2", media2, domain.NewSeason("season-1", domain.SeasonStateActive))
	require.NoError(t, err)
	require.NoError(t, store.Save(contract))

	live, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, live.RemoveEvidence(media))
	require.NoError(t, store.SaveEvidenceRemoval(live))

	pending, err := store.GetConsistent("contract-1")
	require.NoError(t, err)
	require.NoError(t, pending.Submit(caller(t, "player-1")))
	require.NoError(t, store.Save(pending))

	// Act — approve materializes the staged credits.
	adjudicated, err := store.GetConsistent("contract-1")
	require.NoError(t, err)
	credits, err := adjudicated.Approve()
	require.NoError(t, err)
	require.NoError(t, store.SaveApproved(adjudicated, credits))

	// Assert
	reloaded, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	require.Equal(t, domain.ContractCompleted, reloaded.State)
	require.True(t, reloaded.EvidenceRemoved(media),
		"the retraction record must survive approval draining pending credits")
	require.Contains(t, reloaded.RetractedEvidence(), string(media))
	require.False(t, reloaded.EvidenceRemoved(media2))
}

// TEST-INF-MCF-016-001b: the retraction set survives rejection too — reject
// clears pending credits entirely, so only the durable set can keep the
// retracted URI ineligible.
func TestContractStore_RetractedEvidenceSurvivesRejection(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t81-rev-reject")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	media2, err := domain.NewMediaURI("evidence/contract-1/def-456", "contract-1")
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-2", media2, domain.NewSeason("season-1", domain.SeasonStateActive))
	require.NoError(t, err)
	require.NoError(t, store.Save(contract))

	live, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, live.RemoveEvidence(media))
	require.NoError(t, store.SaveEvidenceRemoval(live))

	pending, err := store.GetConsistent("contract-1")
	require.NoError(t, err)
	require.NoError(t, pending.Submit(caller(t, "player-1")))
	require.NoError(t, store.Save(pending))

	// Act — reject discards every staged credit.
	adjudicated, err := store.GetConsistent("contract-1")
	require.NoError(t, err)
	require.NoError(t, adjudicated.Reject())
	require.NoError(t, store.SaveRejected(adjudicated))

	// Assert
	reloaded, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	require.Equal(t, domain.ContractDisqualified, reloaded.State)
	require.Empty(t, reloaded.PendingCredits())
	require.True(t, reloaded.EvidenceRemoved(media),
		"the retraction record must survive rejection clearing pending credits")
}
