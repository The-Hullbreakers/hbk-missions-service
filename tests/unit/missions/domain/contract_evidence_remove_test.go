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
// readback, even staged under the caller's own recipient.
func TestCanReadOwnEvidence_RemovedMediaDenied(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	member := contractMember(t, "player-1")
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, contract.RemoveEvidence(uri))

	// Act / Assert
	require.True(t, contract.EvidenceRemoved(uri))
	require.False(t, contract.CanReadOwnEvidence(member, uri))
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
	require.False(t, contract.CanReadOwnEvidence(contractMember(t, "player-1"), uri))
}

// TEST-0080-DOM-008: a reference flagged removed can never be re-staged —
// confirm rejects it even while an orphaned blob still exists in storage.
// A different, live reference still confirms normally.
func TestConfirmWithMedia_RejectsRemovedMedia(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	removed := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, contract.RemoveEvidence(removed))

	// Act / Assert — the retracted reference is rejected...
	_, err := contract.ConfirmWithMedia("objective-1", "unit-2", removed, season)
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)

	// ...while fresh media on a new unit still stages.
	fresh := readbackURI(t, "evidence/contract-1/def-456", "contract-1")
	credit, err := contract.ConfirmWithMedia("objective-1", "unit-2", fresh, season)
	require.NoError(t, err)
	require.Equal(t, fresh, credit.MediaURI)
	require.False(t, credit.Removed)
}
