package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// legacyRemovedContract rebuilds the shape a contract has when its only
// retraction record is the removed flag on a pending credit — the state
// rows written before the durable retraction set existed are loaded into.
// The confirmation identity is the real one so verdicts and replacement
// resolve the staged credit.
func legacyRemovedContract(t *testing.T, state domain.ContractState) *domain.MissionContract {
	t.Helper()
	confirmationID, err := domain.NewConfirmationID("contract-1", "objective-1", "unit-1", "player-1")
	require.NoError(t, err)
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		state, true, "", "season-1",
		[]string{confirmationID.String()}, nil,
		[]domain.MeritCredit{{
			ConfirmationID: confirmationID.String(),
			ObjectiveID:    "objective-1",
			UnitID:         "unit-1",
			RecipientID:    "player-1",
			SeasonID:       "season-1",
			Category:       "BOUNTY_HUNTING",
			Track:          domain.TrackIndividual,
			ContractID:     "contract-1",
			Amount:         100,
			MediaURI:       "evidence/contract-1/legacy-removed",
			Removed:        true,
		}})
	freezeTerms(t, contract, domain.NewObjectiveNamed("objective-1", "objective-1", "", "BOUNTY_HUNTING", 100, 0, 0))
	return contract
}

// TEST-0082-DOM-001: rejecting a contract whose only retraction record is
// a removed flag must migrate the URI into the durable retraction set —
// adjudication can never reopen read access to the retracted object.
func TestReject_PreservesFlagOnlyRetraction(t *testing.T) {
	// Arrange
	contract := legacyRemovedContract(t, domain.ContractPendingValidation)
	uri := readbackURI(t, "evidence/contract-1/legacy-removed", "contract-1")

	// Act
	require.NoError(t, contract.Reject())

	// Assert — pending credits drained; the retraction record endures.
	require.Empty(t, contract.PendingCredits())
	require.True(t, contract.EvidenceRemoved(uri))
	require.Contains(t, contract.RetractedEvidence(), string(uri))
}

// TEST-0082-DOM-002: a per-unit verdict that drops the credit carrying a
// flag-only retraction preserves the record the same way.
func TestApproveVerdict_PreservesFlagOnlyRetraction(t *testing.T) {
	// Arrange
	contract := legacyRemovedContract(t, domain.ContractPendingValidation)
	uri := readbackURI(t, "evidence/contract-1/legacy-removed", "contract-1")

	// Act — reject the only staged unit.
	_, err := contract.ApproveWithVerdict([]domain.UnitRef{
		{ObjectiveID: "objective-1", UnitID: "unit-1"},
	})

	// Assert
	require.NoError(t, err)
	require.True(t, contract.EvidenceRemoved(uri))
	require.Contains(t, contract.RetractedEvidence(), string(uri))
}

// TEST-0082-DOM-003: replacing flag-only retracted media keeps the old
// reference permanently ineligible — the swap must not erase the last
// retraction record for legacy rows.
func TestReplaceEvidence_PreservesFlagOnlyRetraction(t *testing.T) {
	// Arrange
	contract := legacyRemovedContract(t, domain.ContractInProgress)
	old := readbackURI(t, "evidence/contract-1/legacy-removed", "contract-1")
	fresh := readbackURI(t, "evidence/contract-1/fresh-456", "contract-1")

	// Act
	_, err := contract.ReplaceEvidence("objective-1", "unit-1", fresh)

	// Assert — the credit now carries live media; the old URI stays retracted.
	require.NoError(t, err)
	require.True(t, contract.EvidenceRemoved(old))
	require.False(t, contract.EvidenceRemoved(fresh))
}
