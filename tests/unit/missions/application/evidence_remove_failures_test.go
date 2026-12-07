package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0080-APP-006: a traversal-shaped object id fails media validation
// before any domain or storage effect.
func TestRemoveEvidenceHandler_RejectsTraversalObject(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	journal := &removalJournal{}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, &journalMarker{journal: journal}, &journalRemover{journal: journal})

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "../escape")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, journal.events)
}

// TEST-0080-APP-007: a blob delete failure after the committed flag is
// reported but does not fail the use case — the persisted flag already
// blocks every read path.
func TestRemoveEvidenceHandler_DeleteFailureStillSucceeds(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	broken := errors.New("storage unavailable")
	journal := &removalJournal{}
	remover := &journalRemover{journal: journal, err: broken}
	reported := []error{}
	handler := application.NewRemoveEvidenceHandler(
		fixedContractStore{contract: contract},
		&journalWriter{journal: journal}, &journalMarker{journal: journal}, remover).
		WithDeleteFailureReporter(func(err error) { reported = append(reported, err) })

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "abc-123")

	// Assert
	require.NoError(t, err)
	require.Equal(t, []error{broken, broken}, reported)
	require.Equal(t, []string{"save-removal", "delete", "delete"}, journal.events)
}

// TEST-0080-APP-010: a removal raced against a concurrent submit hits the
// fenced Save — the stored contract is no longer in progress, so the
// failure resolves ErrContractNotInProgress instead of a generic write
// error.
func TestRemoveEvidenceHandler_RacedRemoveReturnsNotInProgress(t *testing.T) {
	// Arrange — the first read stages media in progress; the recheck read
	// sees the contract already submitted by the racing caller.
	journal := &removalJournal{}
	writer := &journalWriter{journal: journal, err: errors.New("conditional check failed")}
	flip := &flippingStore{contracts: []*domain.MissionContract{
		stagedMediaContract(t), pendingValidationContract(t),
	}}
	handler := application.NewRemoveEvidenceHandler(flip, writer, &journalMarker{journal: journal}, &journalRemover{journal: journal})

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "abc-123")

	// Assert
	require.ErrorIs(t, err, domain.ErrContractNotInProgress)
	require.Equal(t, []string{"save-removal"}, journal.events,
		"the blob delete must not run after a failed save")
}

// consistentFlipStore returns the stale in-progress snapshot on Get but the
// committed pending-validation state on GetConsistent — proving the
// post-failure recheck uses the strong read when the store offers it.
type consistentFlipStore struct {
	weak, strong        *domain.MissionContract
	consistentReadCalls int
}

func (s *consistentFlipStore) Get(string) (*domain.MissionContract, error) {
	return s.weak, nil
}

func (s *consistentFlipStore) GetConsistent(string) (*domain.MissionContract, error) {
	s.consistentReadCalls++
	return s.strong, nil
}

// TEST-0080-APP-018: the raced-remove recheck reads strongly — an
// eventually-consistent Get could still show IN_PROGRESS and mask the
// committed submit as a generic write failure.
func TestRemoveEvidenceHandler_RacedRemoveReadsConsistent(t *testing.T) {
	// Arrange
	journal := &removalJournal{}
	writer := &journalWriter{journal: journal, err: errors.New("conditional check failed")}
	store := &consistentFlipStore{
		weak:   stagedMediaContract(t),
		strong: pendingValidationContract(t),
	}
	handler := application.NewRemoveEvidenceHandler(store, writer, &journalMarker{journal: journal}, &journalRemover{journal: journal})

	// Act
	err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "abc-123")

	// Assert
	require.ErrorIs(t, err, domain.ErrContractNotInProgress)
	require.Equal(t, 1, store.consistentReadCalls)
	require.Equal(t, []string{"save-removal"}, journal.events)
}
