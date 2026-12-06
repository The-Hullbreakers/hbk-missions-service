package dynamodb_test

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-INF-MCF-028-001: flag-only evidence retraction stays available after
// the season closes — the focused write changes no merit or standing, so it
// bypasses the credit-bearing season fence that rejects ordinary saves.
func TestContractStore_SaveEvidenceRemovalAfterSeasonFinalize(t *testing.T) {
	// Arrange — contract with a staged credit while the season is active.
	store, client, table := chg0053Fixture(t, "t81-removal-finalized")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	require.NoError(t, store.Save(contract))

	// Season closes: the stored season row flips to FINALIZED.
	_, err := client.Client().UpdateItem(t.Context(), &dynamodb.UpdateItemInput{
		TableName: aws.String(table),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "SEASON"},
			"SK": &types.AttributeValueMemberS{Value: "season-1"},
		},
		UpdateExpression: aws.String("SET #state = :finalized"),
		ExpressionAttributeNames: map[string]string{
			"#state": "State",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":finalized": &types.AttributeValueMemberS{Value: string(domain.SeasonStateFinalized)},
		},
	})
	require.NoError(t, err)

	// An ordinary credit-bearing save is fenced out — the season is closed.
	stale, err := store.Get("contract-1")
	require.NoError(t, err)
	require.Error(t, store.Save(stale))

	// Act — the focused removal write still commits.
	live, err := store.Get("contract-1")
	require.NoError(t, err)
	loadedRevision := live.Revision()
	require.NoError(t, live.RemoveEvidence(media))
	require.NoError(t, store.SaveEvidenceRemoval(live))

	// Assert — flags and the durable retraction set persisted; revision advanced.
	stored, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	require.Equal(t, domain.ContractInProgress, stored.State)
	credits := stored.PendingCredits()
	require.Len(t, credits, 1)
	require.True(t, credits[0].Removed)
	require.Equal(t, media, credits[0].MediaURI)
	require.Contains(t, stored.RetractedEvidence(), string(media))
	require.Equal(t, loadedRevision+1, stored.Revision())
	require.Equal(t, stored.Revision(), live.Revision(),
		"the writer's local revision advances with the committed write")
}

// TEST-INF-MCF-028-001b: the focused removal write is fenced on the contract
// revision like every other whole-contract mutation — a stale snapshot
// conflicts instead of overwriting a newer committed state.
func TestContractStore_SaveEvidenceRemovalConflictsOnStaleRevision(t *testing.T) {
	// Arrange — two independent retractions would need two URIs; instead a
	// single removal commits, then a second stale removal snapshot (taken
	// before it) must conflict.
	store, client, table := chg0053Fixture(t, "t81-removal-stale")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	require.NoError(t, store.Save(contract))

	stale, err := store.Get("contract-1")
	require.NoError(t, err)

	live, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, live.RemoveEvidence(media))
	require.NoError(t, store.SaveEvidenceRemoval(live))

	// Act — mutate the stale snapshot differently (it still sees live media)
	// and attempt the focused write.
	staleCredit := stale.PendingCredits()
	require.Len(t, staleCredit, 1)
	require.False(t, staleCredit[0].Removed)
	require.NoError(t, stale.RemoveEvidence(media))
	err = store.SaveEvidenceRemoval(stale)

	// Assert
	require.ErrorIs(t, err, domain.ErrContractWriteConflict)
	stored, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	require.Equal(t, live.Revision(), stored.Revision())
}
