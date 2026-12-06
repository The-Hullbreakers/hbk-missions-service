package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

func TestSubmitContract_MemberSubmitsAndPersists(t *testing.T) {
	contract := inProgressContractWithEvidence(t)
	store := &reviewStore{contract: contract}
	handler := application.NewSubmitContractHandler(store, store)

	err := handler.Handle(lifecycleMember(t), "c-1")

	require.NoError(t, err)
	require.False(t, store.saved == nil || store.saved.State != domain.ContractPendingValidation)
	require.False(t, store.credits != nil || store.saveCalls != 1)
}

// TEST-0063-APP-002: an in-progress contract with no media-backed staged
// credit cannot enter review — nothing is saved and the state is unchanged.
func TestSubmitContract_RejectsWithoutStagedEvidence(t *testing.T) {
	// Arrange
	contract := inProgressContract(t)
	store := &reviewStore{contract: contract}
	handler := application.NewSubmitContractHandler(store, store)

	// Act
	err := handler.Handle(lifecycleMember(t), "c-1")

	// Assert
	require.ErrorIs(t, err, domain.ErrContractEvidenceRequired)
	require.False(t, store.saved != nil || store.saveCalls != 0)
	require.Equal(t, domain.ContractInProgress, contract.State)
}

func TestSubmitContract_RejectsOutsider(t *testing.T) {
	contract := inProgressContract(t)
	store := &reviewStore{contract: contract}
	handler := application.NewSubmitContractHandler(store, store)

	err := handler.Handle(lifecycleOutsider(t), "c-1")

	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Nil(t, store.saved)
}

func TestSubmitContract_RejectsNonInProgress(t *testing.T) {
	contract := lifecycleFixture(t, nil)
	store := &reviewStore{contract: contract}
	handler := application.NewSubmitContractHandler(store, store)

	err := handler.Handle(lifecycleMember(t), "c-1")

	require.ErrorIs(t, err, domain.ErrContractStateInvalid)
}

// TEST-0080-APP-011: a submit raced by a concurrent submit hits the
// fenced Save — the recheck sees the stored contract already out of
// IN_PROGRESS, so the conflict resolves ErrContractNotInProgress instead
// of a generic write error.
func TestSubmitContract_RacedSubmitReturnsNotInProgress(t *testing.T) {
	// Arrange — first read is in progress; the post-failure recheck sees
	// the contract the racing submit already moved to PENDING_VALIDATION.
	store := &flippingStore{contracts: []*domain.MissionContract{
		inProgressContractWithEvidence(t), pendingValidationContract(t),
	}}
	journal := &removalJournal{}
	writer := &journalWriter{journal: journal, err: errors.New("conditional check failed")}
	handler := application.NewSubmitContractHandler(store, writer)

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "c-1")

	// Assert
	require.ErrorIs(t, err, domain.ErrContractNotInProgress)
}

// TEST-0081-APP-008: a submit whose fenced write conflicts on the contract
// revision reloads once and re-evaluates the evidence bar against current
// state — a teammate's committed retraction resolves EVIDENCE_REQUIRED
// instead of resurrecting the removed flag.
func TestSubmitContract_ReloadsAndReevaluatesOnWriteConflict(t *testing.T) {
	// Arrange — stale snapshot still shows live media; the reloaded contract
	// carries the retraction a teammate committed meanwhile.
	stale := inProgressContractWithEvidence(t)
	fresh := inProgressContractWithEvidence(t)
	uri, err := domain.NewMediaURI("evidence/c-1/u1", "c-1")
	require.NoError(t, err)
	require.NoError(t, fresh.RemoveEvidence(uri))
	store := &sequenceContractStore{contracts: []*domain.MissionContract{stale, fresh}}
	writer := &flakyWriter{errs: []error{domain.ErrContractWriteConflict}}
	handler := application.NewSubmitContractHandler(store, writer)

	// Act
	err = handler.Handle(lifecycleMember(t), "c-1")

	// Assert — the reload re-evaluated the evidence bar: the retracted
	// contract rejects before a second write is attempted.
	require.ErrorIs(t, err, domain.ErrContractEvidenceRequired)
	require.Equal(t, 2, store.gets)
	require.Equal(t, 1, writer.calls)
	require.Equal(t, domain.ContractInProgress, fresh.State)
}
