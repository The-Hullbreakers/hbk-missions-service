package dynamodb_test

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0083-INF-001: the attached-evidence manifest round-trips through
// save/load — media staged on a confirmation reloads as attached.
func TestContractStore_EvidenceManifestRoundTrips(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t83-gallery-roundtrip")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	require.NoError(t, store.Save(contract))

	// Act
	reloaded, err := store.GetConsistent("contract-1")
	require.NoError(t, err)

	// Assert
	entries := reloaded.AttachedEvidence()
	require.Len(t, entries, 1)
	require.Equal(t, media, entries[0].MediaURI)
	require.Equal(t, "objective-1", entries[0].ObjectiveID)
	require.Equal(t, "unit-1", entries[0].UnitID)
	require.Equal(t, "player-1", entries[0].RecipientID)
}

// TEST-0083-INF-002: the manifest survives adjudication writes — approval
// keeps the surviving entries as evidence history; a verdict-rejected
// unit's URI is dropped.
func TestContractStore_EvidenceManifestSurvivesApproval(t *testing.T) {
	// Arrange — two staged units; the verdict rejects the first.
	store, client, table := chg0053Fixture(t, "t83-gallery-approve")
	seedActiveSeason(t, client, table, "season-1")
	contract, _ := bug0081MediaContract(t, "contract-1")
	media2, err := domain.NewMediaURI("evidence/contract-1/def-456", "contract-1")
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-2", media2, domain.NewSeason("season-1", domain.SeasonStateActive))
	require.NoError(t, err)
	require.NoError(t, store.Save(contract))

	pending, err := store.GetConsistent("contract-1")
	require.NoError(t, err)
	require.NoError(t, pending.Submit(caller(t, "player-1")))
	require.NoError(t, store.Save(pending))

	// Act — approve with a verdict rejecting unit-1.
	adjudicated, err := store.GetConsistent("contract-1")
	require.NoError(t, err)
	credits, err := adjudicated.ApproveWithVerdict([]domain.UnitRef{{ObjectiveID: "objective-1", UnitID: "unit-1"}})
	require.NoError(t, err)
	require.NoError(t, store.SaveApproved(adjudicated, credits))

	// Assert — the surviving unit's media stays attached history.
	reloaded, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	require.Equal(t, domain.ContractCompleted, reloaded.State)
	entries := reloaded.AttachedEvidence()
	require.Len(t, entries, 1)
	require.Equal(t, media2, entries[0].MediaURI)
	require.False(t, reloaded.EvidenceRemoved(media2))
	require.True(t, reloaded.CanReadContractEvidence(caller(t, "player-1"), media2))
}

// TEST-0083-INF-003: the focused evidence-removal write persists the
// manifest drop — a reloaded contract no longer reports the retracted
// URI as attached while the surviving entry remains.
func TestContractStore_EvidenceRemovalPersistsManifestDrop(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t83-gallery-remove")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	media2, err := domain.NewMediaURI("evidence/contract-1/def-456", "contract-1")
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-2", media2, domain.NewSeason("season-1", domain.SeasonStateActive))
	require.NoError(t, err)
	require.NoError(t, store.Save(contract))

	// Act — flag-only removal through the focused write.
	live, err := store.Get("contract-1")
	require.NoError(t, err)
	require.NoError(t, live.RemoveEvidence(media))
	require.NoError(t, store.SaveEvidenceRemoval(live))

	// Assert
	reloaded, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	entries := reloaded.AttachedEvidence()
	require.Len(t, entries, 1)
	require.Equal(t, media2, entries[0].MediaURI)
	require.False(t, reloaded.CanReadContractEvidence(caller(t, "player-1"), media))
	require.True(t, reloaded.CanReadContractEvidence(caller(t, "player-1"), media2))
}

// TEST-0083-INF-004: a full rejection keeps the manifest as evidence
// history — DISQUALIFIED contracts still report their attached media.
func TestContractStore_EvidenceManifestSurvivesRejection(t *testing.T) {
	// Arrange
	store, client, table := chg0053Fixture(t, "t83-gallery-reject")
	seedActiveSeason(t, client, table, "season-1")
	contract, media := bug0081MediaContract(t, "contract-1")
	require.NoError(t, store.Save(contract))

	pending, err := store.GetConsistent("contract-1")
	require.NoError(t, err)
	require.NoError(t, pending.Submit(caller(t, "player-1")))
	require.NoError(t, store.Save(pending))

	// Act
	adjudicated, err := store.GetConsistent("contract-1")
	require.NoError(t, err)
	require.NoError(t, adjudicated.Reject())
	require.NoError(t, store.SaveRejected(adjudicated))

	// Assert
	reloaded, getErr := store.GetConsistent("contract-1")
	require.NoError(t, getErr)
	require.Equal(t, domain.ContractDisqualified, reloaded.State)
	require.Empty(t, reloaded.PendingCredits())
	entries := reloaded.AttachedEvidence()
	require.Len(t, entries, 1)
	require.Equal(t, media, entries[0].MediaURI)

	// The stored item itself proves manifest independence: Reject cleared
	// every pending credit, so the surviving EvidenceMedia attribute can
	// only come from the persisted manifest — not from credit re-derivation.
	item, err := client.Client().GetItem(t.Context(), &awsdynamodb.GetItemInput{
		TableName: aws.String(table),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "CONTRACT"},
			"SK": &types.AttributeValueMemberS{Value: "contract-1"},
		},
		ConsistentRead: aws.Bool(true),
	})
	require.NoError(t, err)
	require.NotNil(t, item.Item)
	_, creditsStored := item.Item["PendingCredits"]
	require.False(t, creditsStored, "rejection must drain staged credits")
	manifest, ok := item.Item["EvidenceMedia"].(*types.AttributeValueMemberL)
	require.True(t, ok, "the manifest must persist as its own attribute")
	require.Len(t, manifest.Value, 1)
	entry, ok := manifest.Value[0].(*types.AttributeValueMemberM)
	require.True(t, ok)
	uri, ok := entry.Value["MediaURI"].(*types.AttributeValueMemberS)
	require.True(t, ok)
	require.Equal(t, string(media), uri.Value)
}
