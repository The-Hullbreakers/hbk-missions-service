package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0081-APP-014: a storage failure probing the object on the unstaged
// path propagates — the handler never deletes on an unverifiable reference.
func TestRemoveEvidenceHandler_UnstagedExistsFailurePropagates(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	broken := errors.New("storage unavailable")
	journal := &removalJournal{}
	objects := &fakeEvidenceStore{existsErr: broken}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, &journalMarker{journal: journal}, objects)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "ghost")

	// Assert
	require.ErrorIs(t, err, broken)
	require.Empty(t, journal.events)
}

// TEST-0081-APP-015: a failed marker withdraw propagates — swallowing it
// would leave the tombstone committed and block every later credit-bearing
// write on the contract.
func TestRemoveEvidenceHandler_UnstagedWithdrawFailurePropagates(t *testing.T) {
	// Arrange — the consistent re-read sees a credit that committed
	// meanwhile; withdrawing the marker fails transiently.
	before := stagedMediaContract(t)
	after := stagedMediaContract(t)
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	raced, err := domain.NewMediaURI("evidence/contract-1/raced", "contract-1")
	require.NoError(t, err)
	_, err = after.ConfirmWithMedia("objective-1", "unit-2", raced, season)
	require.NoError(t, err)

	broken := errors.New("dynamodb unavailable")
	journal := &removalJournal{}
	marker := &journalMarker{journal: journal, withdrawErr: broken}
	remover := &journalRemover{journal: journal, stored: true}
	store := &sequenceContractStore{contracts: []*domain.MissionContract{before, after}}
	handler := application.NewRemoveEvidenceHandler(store, &flakyWriter{}, marker, remover)

	// Act
	err = handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "raced")

	// Assert — the withdraw failure surfaces for retry; nothing deletes.
	require.ErrorIs(t, err, broken)
	require.Equal(t, []string{"mark", "withdraw"}, journal.events)
	require.Equal(t, 0, remover.calls)
}

// TEST-0081-APP-016: a second-write failure inside the conflict retry
// propagates — the reload happened once and the fresh snapshot's own write
// error is the result.
func TestRemoveEvidenceHandler_RetryWriteFailurePropagates(t *testing.T) {
	// Arrange
	store := &sequenceContractStore{contracts: []*domain.MissionContract{
		stagedMediaContract(t), stagedMediaContract(t),
	}}
	journal := &removalJournal{}
	marker := &journalMarker{journal: journal}
	remover := &journalRemover{journal: journal}
	broken := errors.New("conditional check failed")
	writer := &flakyWriter{errs: []error{domain.ErrContractWriteConflict, broken}}
	handler := application.NewRemoveEvidenceHandler(store, writer, marker, remover)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "abc-123")

	// Assert
	require.ErrorIs(t, err, broken)
	require.Equal(t, 2, writer.calls)
}
