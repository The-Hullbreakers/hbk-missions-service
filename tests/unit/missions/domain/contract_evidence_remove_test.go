package domain_test

import (
	"testing"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	"github.com/stretchr/testify/require"
)

// TEST-0080-DOM-001: removing staged media flags the pending credit —
// the media reference is preserved for audit.
func TestRemoveEvidence_FlagsStagedMedia(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")

	// Act
	err := contract.RemoveEvidence(uri)

	// Assert
	require.NoError(t, err)
	credits := contract.PendingCredits()
	require.Len(t, credits, 1)
	require.True(t, credits[0].Removed)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123"), credits[0].MediaURI)
}

// TEST-0080-DOM-002: removal requires an in-progress contract — a
// pending-validation contract rejects.
func TestRemoveEvidence_RejectsNotInProgress(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	require.NoError(t, contract.Submit(contractMember(t, "player-1")))
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")

	// Act
	err := contract.RemoveEvidence(uri)

	// Assert
	require.ErrorIs(t, err, domain.ErrContractNotInProgress)
	require.False(t, contract.PendingCredits()[0].Removed)
}

// TEST-0080-DOM-003: a reference no pending credit records is rejected.
func TestRemoveEvidence_RejectsUnknownMedia(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	uri := readbackURI(t, "evidence/contract-1/other", "contract-1")

	// Act
	err := contract.RemoveEvidence(uri)

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
}

// TEST-0080-DOM-004: a reference already removed cannot be removed again.
func TestRemoveEvidence_RejectsAlreadyRemoved(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, contract.RemoveEvidence(uri))

	// Act
	err := contract.RemoveEvidence(uri)

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
}

// TEST-0080-DOM-005: removed media no longer satisfies the review bar —
// a contract whose only media-backed credit is removed fails submit
// with EVIDENCE_REQUIRED.
func TestContractSubmit_RemovedMediaDoesNotSatisfyEvidence(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	member := contractMember(t, "player-1")
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, contract.RemoveEvidence(uri))

	// Act
	err := contract.Submit(member)

	// Assert
	require.ErrorIs(t, err, domain.ErrContractEvidenceRequired)
	require.Equal(t, domain.ContractInProgress, contract.State)
}

// TEST-0080-DOM-006: a removed reference never qualifies for member
// readback, even attached to the caller's own contract.
func TestCanReadContractEvidence_RemovedMediaDenied(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	member := contractMember(t, "player-1")
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, contract.RemoveEvidence(uri))

	// Act / Assert
	require.True(t, contract.EvidenceRemoved(uri))
	require.False(t, contract.CanReadContractEvidence(member, uri))
}

// TEST-0080-DOM-007: confirm() does not dedupe media references, so two
// pending credits can carry the same URI. Removal must flag every credit
// sharing it — flagging only one would leave a phantom un-removed twin
// that still satisfies the evidence bar after the blob is deleted.
func TestRemoveEvidence_FlagsAllCreditsSharingMedia(t *testing.T) {
	// Arrange
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{
			{RecipientID: "player-1", MediaURI: "evidence/contract-1/abc-123", ConfirmationID: "conf-1"},
			{RecipientID: "player-1", MediaURI: "evidence/contract-1/abc-123", ConfirmationID: "conf-2"},
		})
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")

	// Act
	err := contract.RemoveEvidence(uri)

	// Assert — every matching credit retracted; nothing satisfies the bar.
	require.NoError(t, err)
	credits := contract.PendingCredits()
	require.Len(t, credits, 2)
	for _, credit := range credits {
		require.True(t, credit.Removed)
	}
	require.ErrorIs(t, contract.Submit(contractMember(t, "player-1")), domain.ErrContractEvidenceRequired)
	require.True(t, contract.EvidenceRemoved(uri))
	require.False(t, contract.CanReadContractEvidence(contractMember(t, "player-1"), uri))
}

// TEST-0083-DOM-106: defense in depth — a legacy row whose persisted
// manifest still carries a retracted URI is denied by the retraction
// guard even though the entry is attached, and never listed as attached
// evidence either.
func TestCanReadContractEvidence_PersistedManifestRetractedDenied(t *testing.T) {
	// Arrange — a restored manifest entry over a retracted URI.
	contract := readbackContract(t)
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	contract.RestoreRetractedEvidence([]string{string(uri)})

	// Act / Assert
	require.True(t, contract.EvidenceRemoved(uri))
	require.False(t, contract.CanReadContractEvidence(contractMember(t, "player-1"), uri))
	require.Empty(t, contract.AttachedEvidence())
}
