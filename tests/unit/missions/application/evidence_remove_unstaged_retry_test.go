package application_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0081-APP-006: the unstaged protocol marks the object retracted,
// re-reads the contract consistently, and withdraws the marker instead of
// deleting when a credit committed meanwhile references the object.
func TestRemoveEvidenceHandler_UnstagedWithdrawsWhenCreditAppears(t *testing.T) {
	// Arrange — first read has no credit for "raced"; the consistent
	// re-read after marking sees a confirmation that committed meanwhile.
	before := stagedMediaContract(t)
	after := stagedMediaContract(t)
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	raced, err := domain.NewMediaURI("evidence/contract-1/raced", "contract-1")
	require.NoError(t, err)
	_, err = after.ConfirmWithMedia("objective-1", "unit-2", raced, season)
	require.NoError(t, err)

	journal := &removalJournal{}
	marker := &journalMarker{journal: journal}
	remover := &journalRemover{journal: journal, stored: true}
	store := &sequenceContractStore{contracts: []*domain.MissionContract{before, after}}
	handler := application.NewRemoveEvidenceHandler(store, &flakyWriter{}, marker, remover)

	// Act
	err = handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "raced")

	// Assert — the marker is withdrawn, the blob is kept, nothing deletes.
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Equal(t, []string{"mark", "withdraw"}, journal.events)
	require.Equal(t, 0, remover.calls)
	require.Len(t, marker.withdrawn, 1)
}

// TEST-0081-APP-008: a repeat removal of already-retracted media must still
// clean the blob — the original best-effort delete may have failed. Every
// referencing credit is flagged Removed, so the unstaged path withdraws the
// marker and deletes instead of dead-ending on ErrEvidenceMediaInvalid.
func TestRemoveEvidenceHandler_DeletesBlobWhenOnlyRemovedCreditsReference(t *testing.T) {
	// Arrange — the contract's single pending credit already carries the
	// removed flag on evidence/contract-1/abc-123.
	contract := removedMediaContract()
	journal := &removalJournal{}
	marker := &journalMarker{journal: journal}
	remover := &journalRemover{journal: journal, stored: true}
	writer := &journalWriter{journal: journal}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract}, writer, marker, remover)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "abc-123")

	// Assert — marker withdrawn before the delete so a failed delete stays
	// retryable and no credit-bearing write can wedge on the tombstone.
	require.NoError(t, err)
	require.Equal(t, []string{"mark", "withdraw", "delete", "delete"}, journal.events)
	require.Equal(t, []domain.MediaURI{
		"evidence/contract-1/abc-123.thumb",
		"evidence/contract-1/abc-123",
	}, remover.deletes)
	require.Nil(t, writer.saved, "no credit changed — nothing persists")
}

// TEST-0081-APP-007: a fenced-write conflict on the staged path reloads
// the contract once and re-applies the flag against current state.
func TestRemoveEvidenceHandler_ReloadsOnceOnWriteConflict(t *testing.T) {
	// Arrange — the reloaded contract still carries the live credit.
	store := &sequenceContractStore{contracts: []*domain.MissionContract{
		stagedMediaContract(t), stagedMediaContract(t),
	}}
	journal := &removalJournal{}
	marker := &journalMarker{journal: journal}
	remover := &journalRemover{journal: journal}
	writer := &flakyWriter{errs: []error{domain.ErrContractWriteConflict}}
	handler := application.NewRemoveEvidenceHandler(store, writer, marker, remover)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "abc-123")

	// Assert
	require.NoError(t, err)
	require.Equal(t, 2, writer.calls)
	require.True(t, writer.saved.PendingCredits()[0].Removed)
}
