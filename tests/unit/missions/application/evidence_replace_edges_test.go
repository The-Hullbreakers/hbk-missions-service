package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0081-APP-010: a storage failure probing the replacement object
// propagates — the handler never persists on an unverifiable reference.
func TestReplaceEvidenceHandler_PropagatesExistsFailure(t *testing.T) {
	// Arrange
	contract := retractedContract(t)
	broken := errors.New("storage unavailable")
	store := &fakeEvidenceStore{existsErr: broken}
	writer := &flakyWriter{}
	handler := application.NewReplaceEvidenceHandler(
		fixedContractStore{contract: contract}, writer, store)

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-1/def-456")

	// Assert
	require.ErrorIs(t, err, broken)
	require.Equal(t, 0, writer.calls)
}

// TEST-0081-APP-011: without a blob store the use case resolves
// ErrEvidenceMediaInvalid instead of panicking — the same contract the
// confirm and removal handlers apply to a missing evidence port.
func TestReplaceEvidenceHandler_NilStoreRejected(t *testing.T) {
	// Arrange
	contract := retractedContract(t)
	writer := &flakyWriter{}
	handler := application.NewReplaceEvidenceHandler(
		fixedContractStore{contract: contract}, writer, nil)

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-1/def-456")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Equal(t, 0, writer.calls)
}

// TEST-0081-APP-012: a reference outside the contract's media prefix is
// rejected before any storage probe.
func TestReplaceEvidenceHandler_RejectsForeignMediaURI(t *testing.T) {
	// Arrange
	contract := retractedContract(t)
	store := &fakeEvidenceStore{exists: map[string]bool{
		"evidence/contract-2/def-456": true,
	}}
	writer := &flakyWriter{}
	handler := application.NewReplaceEvidenceHandler(
		fixedContractStore{contract: contract}, writer, store)

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-2/def-456")

	// Assert
	require.Error(t, err)
	require.Equal(t, 0, writer.calls)
}

// TEST-0081-APP-013: a contract-store failure propagates unchanged.
func TestReplaceEvidenceHandler_PropagatesStoreError(t *testing.T) {
	// Arrange
	handler := application.NewReplaceEvidenceHandler(
		failingContractStore{}, &flakyWriter{},
		&fakeEvidenceStore{exists: map[string]bool{}})

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-1/x")

	// Assert
	require.Error(t, err)
}
