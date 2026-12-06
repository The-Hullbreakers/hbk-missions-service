package application_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0081-APP-002: a caller outside the roster holding no privileged
// role is denied before any storage or persistence effect.
func TestReplaceEvidenceHandler_RejectsOutsider(t *testing.T) {
	// Arrange
	contract := retractedContract(t)
	store := &fakeEvidenceStore{exists: map[string]bool{
		"evidence/contract-1/def-456": true,
	}}
	writer := &flakyWriter{}
	handler := application.NewReplaceEvidenceHandler(
		fixedContractStore{contract: contract}, writer, store)

	// Act
	_, err := handler.Handle(testIdentity(t, "player-9", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-1/def-456")

	// Assert
	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Equal(t, 0, writer.calls)
}

// TEST-0081-APP-003: replacement requires a stored contract-owned object —
// a missing blob resolves EVIDENCE_MEDIA_INVALID before persistence.
func TestReplaceEvidenceHandler_RejectsMissingObject(t *testing.T) {
	// Arrange
	contract := retractedContract(t)
	store := &fakeEvidenceStore{exists: map[string]bool{}}
	writer := &flakyWriter{}
	handler := application.NewReplaceEvidenceHandler(
		fixedContractStore{contract: contract}, writer, store)

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-1/ghost")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Equal(t, 0, writer.calls)
}

// TEST-0081-APP-004: a unit whose media is still live cannot be replaced —
// the domain rejects and nothing persists.
func TestReplaceEvidenceHandler_RejectsLiveMedia(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	store := &fakeEvidenceStore{exists: map[string]bool{
		"evidence/contract-1/def-456": true,
	}}
	writer := &flakyWriter{}
	handler := application.NewReplaceEvidenceHandler(
		fixedContractStore{contract: contract}, writer, store)

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-1/def-456")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Equal(t, 0, writer.calls)
}

// TEST-0081-APP-005: a fenced-write conflict reloads the contract once and
// re-applies the replacement against current state.
func TestReplaceEvidenceHandler_ReloadsOnceOnWriteConflict(t *testing.T) {
	// Arrange — the reloaded contract still carries the retracted credit.
	store := &sequenceContractStore{contracts: []*domain.MissionContract{
		retractedContract(t), retractedContract(t),
	}}
	evidence := &fakeEvidenceStore{exists: map[string]bool{
		"evidence/contract-1/def-456": true,
	}}
	writer := &flakyWriter{errs: []error{domain.ErrContractWriteConflict}}
	handler := application.NewReplaceEvidenceHandler(store, writer, evidence)

	// Act
	credit, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "evidence/contract-1/def-456")

	// Assert
	require.NoError(t, err)
	require.Equal(t, domain.MediaURI("evidence/contract-1/def-456"), credit.MediaURI)
	require.Equal(t, 2, writer.calls)
}
