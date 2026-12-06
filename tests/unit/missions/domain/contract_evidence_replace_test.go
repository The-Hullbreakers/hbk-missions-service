package domain_test

import (
	"testing"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	"github.com/stretchr/testify/require"
)

// replaceableContract builds an IN_PROGRESS contract whose single staged
// credit carries retracted media — the shape a completed removal leaves.
func replaceableContract(t *testing.T) *domain.MissionContract {
	t.Helper()
	contract := readbackContract(t)
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, contract.RemoveEvidence(uri))
	return contract
}

// TEST-0081-DOM-003: replacement attaches fresh validated media to the
// existing staged credit — no second credit, no progress advance, and the
// unit still cannot be confirmed again.
func TestReplaceEvidence_AttachesFreshMediaToRetractedCredit(t *testing.T) {
	// Arrange
	contract := replaceableContract(t)
	fresh := readbackURI(t, "evidence/contract-1/def-456", "contract-1")

	// Act
	credit, err := contract.ReplaceEvidence("objective-1", "unit-1", fresh)

	// Assert
	require.NoError(t, err)
	require.Equal(t, fresh, credit.MediaURI)
	require.False(t, credit.Removed)
	pending := contract.PendingCredits()
	require.Len(t, pending, 1)
	require.Equal(t, fresh, pending[0].MediaURI)
	require.False(t, pending[0].Removed)

	// The unit was already confirmed — a second confirm still conflicts and
	// the contract can now satisfy the submit evidence bar.
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-1", fresh, season)
	require.ErrorIs(t, err, domain.ErrDuplicateConfirmation)
	require.NoError(t, contract.Submit(contractMember(t, "player-1")))
}

// TEST-0081-DOM-004: replacement is only for retracted credits — a live
// media credit, an unknown unit, and an empty reference all reject.
func TestReplaceEvidence_RejectsNonRetractedTargets(t *testing.T) {
	// Arrange — live credit (no removal).
	live := readbackContract(t)
	fresh := readbackURI(t, "evidence/contract-1/def-456", "contract-1")

	// Act / Assert — live media cannot be swapped through this operation.
	_, err := live.ReplaceEvidence("objective-1", "unit-1", fresh)
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)

	// Arrange — retracted credit.
	contract := replaceableContract(t)

	// Act / Assert — unknown unit.
	_, err = contract.ReplaceEvidence("objective-1", "unit-unknown", fresh)
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)

	// Act / Assert — empty media reference.
	_, err = contract.ReplaceEvidence("objective-1", "unit-1", "")
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
}

// TEST-0081-DOM-005: the retracted reference stays ineligible — it can
// never be attached again, even to the credit it was removed from.
func TestReplaceEvidence_RejectsRetractedTarget(t *testing.T) {
	// Arrange
	contract := replaceableContract(t)
	old := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")

	// Act / Assert — re-attaching the retracted URI is rejected.
	_, err := contract.ReplaceEvidence("objective-1", "unit-1", old)
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)

	// The credit still carries the retracted media.
	pending := contract.PendingCredits()
	require.Len(t, pending, 1)
	require.True(t, pending[0].Removed)
	require.Equal(t, old, pending[0].MediaURI)
}

// TEST-0081-DOM-006: replacement requires an in-progress contract — a
// pending-validation contract rejects.
func TestReplaceEvidence_RejectsNotInProgress(t *testing.T) {
	// Arrange — two credits so the contract can still submit after one is
	// retracted.
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{
			{RecipientID: "player-1", MediaURI: "evidence/contract-1/retracted", ConfirmationID: "conf-1", Removed: true},
			{RecipientID: "player-1", MediaURI: "evidence/contract-1/live", ConfirmationID: "conf-2"},
		})
	fresh := readbackURI(t, "evidence/contract-1/def-456", "contract-1")
	require.NoError(t, contract.Submit(contractMember(t, "player-1")))

	// Act
	_, err := contract.ReplaceEvidence("objective-1", "unit-1", fresh)

	// Assert
	require.ErrorIs(t, err, domain.ErrContractNotInProgress)
}
