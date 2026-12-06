package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0080-APP-001: an authorized member removes the media staged on a
// pending credit — the flag persists through Save before the blob delete
// runs, and the credit keeps its media reference.
func TestRemoveEvidenceHandler_MemberRemovesStagedMedia(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	journal := &removalJournal{}
	writer := &journalWriter{journal: journal}
	remover := &journalRemover{journal: journal}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract}, writer, remover)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "abc-123")

	// Assert
	require.NoError(t, err)
	require.Equal(t, []string{"save", "delete"}, journal.events)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123"), remover.deleted)
	saved := writer.saved.PendingCredits()
	require.Len(t, saved, 1)
	require.True(t, saved[0].Removed)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123"), saved[0].MediaURI)
}

// TEST-0080-APP-002: a caller outside the roster holding no privileged
// role is denied before any persistence or storage effect.
func TestRemoveEvidenceHandler_RejectsOutsider(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	journal := &removalJournal{}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, &journalRemover{journal: journal})

	// Act
	err := handler.Handle(testIdentity(t, "player-9", nil), "contract-1", "abc-123")

	// Assert
	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, journal.events)
}

// TEST-0080-APP-003: removal is an in-progress affair — a pending
// contract rejects with ErrContractNotInProgress.
func TestRemoveEvidenceHandler_RejectsNotInProgress(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	member := testIdentity(t, "player-1", nil)
	require.NoError(t, contract.Submit(member))
	journal := &removalJournal{}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, &journalRemover{journal: journal})

	// Act
	err := handler.Handle(member, "contract-1", "abc-123")

	// Assert
	require.ErrorIs(t, err, domain.ErrContractNotInProgress)
	require.Empty(t, journal.events)
}

// TEST-0080-APP-004: a reference no pending credit records is rejected.
func TestRemoveEvidenceHandler_RejectsUnknownMedia(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	journal := &removalJournal{}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, &journalRemover{journal: journal})

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "other")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, journal.events)
}

// TEST-0080-APP-005: a second removal of the same reference is rejected —
// the operation is not idempotent.
func TestRemoveEvidenceHandler_RejectsAlreadyRemoved(t *testing.T) {
	// Arrange
	contract := removedMediaContract()
	journal := &removalJournal{}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, &journalRemover{journal: journal})

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "abc-123")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, journal.events)
}

// TEST-0080-APP-011: an uploaded object no pending credit references — an
// upload never confirmed — is still retractable: nothing flags, nothing
// saves, and the delete is the whole operation.
func TestRemoveEvidenceHandler_DeletesUnstagedUpload(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	journal := &removalJournal{}
	remover := &journalRemover{journal: journal, stored: true}
	writer := &journalWriter{journal: journal}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract}, writer, remover)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "unstaged")

	// Assert
	require.NoError(t, err)
	require.Equal(t, []string{"delete"}, journal.events)
	require.Equal(t, domain.MediaURI("evidence/contract-1/unstaged"), remover.deleted)
	require.Nil(t, writer.saved, "no credit changed — nothing persists")
}

// TEST-0080-APP-012: an unreferenced object that does not exist in storage
// resolves ErrEvidenceMediaInvalid — the delete never runs.
func TestRemoveEvidenceHandler_RejectsMissingUnstagedUpload(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	journal := &removalJournal{}
	remover := &journalRemover{journal: journal, stored: false}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, remover)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "ghost")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, journal.events)
}

// TEST-0080-APP-013: a failed delete on the unstaged path propagates — with
// no flag committed, the blob delete is the entire effect and the caller
// must be able to retry.
func TestRemoveEvidenceHandler_UnstagedDeleteFailurePropagates(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	broken := errors.New("storage unavailable")
	journal := &removalJournal{}
	remover := &journalRemover{journal: journal, stored: true, err: broken}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, remover)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "unstaged")

	// Assert
	require.ErrorIs(t, err, broken)
	require.Equal(t, []string{"delete"}, journal.events)
}

// TEST-0080-APP-014: without a blob store the use case resolves
// ErrEvidenceMediaInvalid instead of panicking — the same contract the
// confirm handler applies to a missing evidence port.
func TestRemoveEvidenceHandler_NilStoreRejected(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	journal := &removalJournal{}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, nil)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "abc-123")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, journal.events)
}
