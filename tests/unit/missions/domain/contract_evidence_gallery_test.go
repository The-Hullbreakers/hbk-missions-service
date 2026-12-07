package domain_test

import (
	"testing"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	"github.com/stretchr/testify/require"
)

// galleryContract builds an IN_PROGRESS solo contract ready to stage
// media-backed credits for manifest assertions.
func galleryContract(t *testing.T) *domain.MissionContract {
	t.Helper()
	return readbackContract(t)
}

// TEST-0083-DOM-001: confirming a credit with media records the
// attached-evidence manifest entry.
func TestAttachedEvidence_RecordedOnConfirm(t *testing.T) {
	// Arrange
	contract := galleryContract(t)

	// Act
	entries := contract.AttachedEvidence()

	// Assert
	require.Len(t, entries, 1)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123"), entries[0].MediaURI)
	require.Equal(t, "objective-1", entries[0].ObjectiveID)
	require.Equal(t, "unit-1", entries[0].UnitID)
	require.Equal(t, "player-1", entries[0].RecipientID)
}

// TEST-0083-DOM-002: the manifest dedupes by media reference — two credits
// sharing one object produce a single entry.
func TestAttachedEvidence_DedupesByURI(t *testing.T) {
	// Arrange — confirm() does not dedupe media references.
	contract := galleryContract(t)
	media := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	_, err := contract.ConfirmWithMedia("objective-1", "unit-2", media, season)
	require.NoError(t, err)

	// Act / Assert
	require.Len(t, contract.AttachedEvidence(), 1)
}

// TEST-0083-DOM-003: removal drops the URI from the manifest — retracted
// media is never attached evidence.
func TestAttachedEvidence_DroppedOnRemoval(t *testing.T) {
	// Arrange
	contract := galleryContract(t)
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")

	// Act
	require.NoError(t, contract.RemoveEvidence(uri))

	// Assert
	require.Empty(t, contract.AttachedEvidence())
}

// TEST-0083-DOM-004: replacement swaps the manifest entry old -> new.
func TestAttachedEvidence_SwappedOnReplace(t *testing.T) {
	// Arrange
	contract := galleryContract(t)
	old := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, contract.RemoveEvidence(old))
	fresh := readbackURI(t, "evidence/contract-1/new-456", "contract-1")

	// Act
	_, err := contract.ReplaceEvidence("objective-1", "unit-1", fresh)
	require.NoError(t, err)

	// Assert
	entries := contract.AttachedEvidence()
	require.Len(t, entries, 1)
	require.Equal(t, fresh, entries[0].MediaURI)
	require.Equal(t, "unit-1", entries[0].UnitID)
}

// TEST-0083-DOM-005: a verdict-rejected unit's media leaves the manifest;
// surviving units keep theirs.
func TestAttachedEvidence_PrunedOnVerdict(t *testing.T) {
	// Arrange — two staged units with distinct media.
	contract := galleryContract(t)
	media2 := readbackURI(t, "evidence/contract-1/def-456", "contract-1")
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	_, err := contract.ConfirmWithMedia("objective-1", "unit-2", media2, season)
	require.NoError(t, err)
	member := contractMember(t, "player-1")
	require.NoError(t, contract.Submit(member))

	// Act — reject unit-1, approve the rest.
	credits, err := contract.ApproveWithVerdict([]domain.UnitRef{{ObjectiveID: "objective-1", UnitID: "unit-1"}})
	require.NoError(t, err)
	require.Len(t, credits, 1)

	// Assert
	entries := contract.AttachedEvidence()
	require.Len(t, entries, 1)
	require.Equal(t, media2, entries[0].MediaURI)
}

// TEST-0083-DOM-006: a URI shared by two staged credits survives a verdict
// that rejects only one of them — the object is still attached.
func TestAttachedEvidence_SharedURISurvivesVerdict(t *testing.T) {
	// Arrange
	contract := galleryContract(t)
	shared := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	_, err := contract.ConfirmWithMedia("objective-1", "unit-2", shared, season)
	require.NoError(t, err)
	member := contractMember(t, "player-1")
	require.NoError(t, contract.Submit(member))

	// Act — reject unit-1; unit-2 still carries the shared object.
	_, err = contract.ApproveWithVerdict([]domain.UnitRef{{ObjectiveID: "objective-1", UnitID: "unit-1"}})
	require.NoError(t, err)

	// Assert — the entry survives but re-points to the surviving carrier:
	// a verdict-rejected unit's coordinates are never listed as attached.
	entries := contract.AttachedEvidence()
	require.Len(t, entries, 1)
	require.Equal(t, shared, entries[0].MediaURI)
	require.Equal(t, "unit-2", entries[0].UnitID)
	require.Equal(t, "objective-1", entries[0].ObjectiveID)
	require.Equal(t, "player-1", entries[0].RecipientID)
}

// TEST-0083-DOM-007: a full rejection keeps the manifest as evidence
// history (REQ-MCF-005) — DISQUALIFIED does not erase attachment.
func TestAttachedEvidence_KeptOnReject(t *testing.T) {
	// Arrange
	contract := galleryContract(t)
	member := contractMember(t, "player-1")
	require.NoError(t, contract.Submit(member))

	// Act
	require.NoError(t, contract.Reject())

	// Assert
	require.Equal(t, domain.ContractDisqualified, contract.State)
	require.Len(t, contract.AttachedEvidence(), 1)
}
