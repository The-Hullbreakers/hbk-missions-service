package dynamodb_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-INF-MCF-021-001: the review queue follows every DynamoDB result page
// before filtering, so a pending contract after the first page is not hidden.
func TestContractStore_ListPendingReviewReadsAllPages(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t7-list-pagination")
	seedActiveSeason(t, client, table, "season-1")
	padding := strings.Repeat("x", 30*1024)
	for i := 0; i < 45; i++ {
		offer := domain.NewMissionOffer(fmt.Sprintf("offer-fill-%03d", i), "BOUNTY_HUNTING", "season-1")
		offer.Title = padding
		contract := domain.NewMissionContract(fmt.Sprintf("contract-fill-%03d", i), offer, []string{"player-fill"})
		require.NoError(t, store.Save(contract))
	}
	offer := domain.NewMissionOffer("offer-pending", "BOUNTY_HUNTING", "season-1")
	pending := domain.NewMissionContract("zz-pending", offer, []string{"player-1"})
	terms, err := domain.NewContractTerms([]domain.Objective{
		domain.NewObjectiveNamed("objective-1", "objective-1", "", "BOUNTY_HUNTING", 100, 0, 0),
	})
	require.NoError(t, err)
	pending.Terms = terms
	member := caller(t, "player-1")
	require.NoError(t, pending.Start(member))
	media, err := domain.NewMediaURI("evidence/zz-pending/unit-1", "zz-pending")
	require.NoError(t, err)
	_, err = pending.ConfirmWithMedia("objective-1", "unit-1", media, domain.NewSeason("season-1", domain.SeasonStateActive))
	require.NoError(t, err)
	require.NoError(t, pending.Submit(member))
	require.NoError(t, store.Save(pending))

	// Act
	contracts, err := store.ListPendingReview()

	// Assert
	require.NoError(t, err)
	ids := make([]string, 0, len(contracts))
	for _, contract := range contracts {
		ids = append(ids, contract.ContractID)
	}
	require.Contains(t, ids, "zz-pending")
}
