package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0081-APP-014: a non-conflict write failure inside the retry
// propagates — the reload happened once and its own error is the result.
func TestReplaceEvidenceHandler_RetryWriteFailurePropagates(t *testing.T) {
	// Arrange
	store := &sequenceContractStore{contracts: []*domain.MissionContract{
		retractedContract(t), retractedContract(t),
	}}
	broken := errors.New("conditional check failed")
	writer := &flakyWriter{errs: []error{domain.ErrContractWriteConflict, broken}}
	handler := application.NewReplaceEvidenceHandler(store, writer,
		&fakeEvidenceStore{exists: map[string]bool{
			"evidence/contract-1/def-456": true,
		}})

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-1/def-456")

	// Assert
	require.ErrorIs(t, err, broken)
	require.Equal(t, 2, writer.calls)
}

// TEST-0081-APP-015: a caller who lost roster authority between the
// snapshot and the reload is denied on the retry — authority is
// re-evaluated against current state.
func TestReplaceEvidenceHandler_RetryRechecksAuthority(t *testing.T) {
	// Arrange — the reloaded contract no longer rosters the caller.
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	departed := domain.NewMissionContractFromState("contract-1", offer,
		[]string{"player-2"}, domain.ContractInProgress, true, "", "season-1",
		nil, nil, nil)
	store := &sequenceContractStore{contracts: []*domain.MissionContract{
		retractedContract(t), departed,
	}}
	writer := &flakyWriter{errs: []error{domain.ErrContractWriteConflict}}
	handler := application.NewReplaceEvidenceHandler(store, writer,
		&fakeEvidenceStore{exists: map[string]bool{
			"evidence/contract-1/def-456": true,
		}})

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-1/def-456")

	// Assert
	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Equal(t, 1, writer.calls)
}

// flakyExistsStore succeeds on the first Exists probe and fails on every
// later one — simulating a storage outage that begins mid-request.
type flakyExistsStore struct {
	calls int
	err   error
}

func (f *flakyExistsStore) Exists(domain.MediaURI) (bool, error) {
	f.calls++
	if f.calls > 1 {
		return false, f.err
	}
	return true, nil
}

func (f *flakyExistsStore) Delete(domain.MediaURI) error { return nil }

// TEST-0081-APP-016: a storage failure probing the object on the retry
// propagates instead of persisting an unverifiable reference.
func TestReplaceEvidenceHandler_RetryExistsFailurePropagates(t *testing.T) {
	// Arrange
	store := &sequenceContractStore{contracts: []*domain.MissionContract{
		retractedContract(t), retractedContract(t),
	}}
	broken := errors.New("storage unavailable")
	writer := &flakyWriter{errs: []error{domain.ErrContractWriteConflict}}
	handler := application.NewReplaceEvidenceHandler(store, writer,
		&flakyExistsStore{err: broken})

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-1/def-456")

	// Assert
	require.ErrorIs(t, err, broken)
	require.Equal(t, 1, writer.calls)
}
