package domain_test

import (
	"testing"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	"github.com/stretchr/testify/require"
)

// TEST-0081-DOM-001: retraction is durable — the record survives
// adjudication that drains pending credits, so the reference stays
// ineligible for read grants and re-staging forever.
func TestRemoveEvidence_SurvivesAdjudication(t *testing.T) {
	// Arrange — two staged credits; only the first carries retracted media.
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{
			{RecipientID: "player-1", MediaURI: "evidence/contract-1/retracted", ConfirmationID: "conf-1"},
			{RecipientID: "player-1", MediaURI: "evidence/contract-1/live", ConfirmationID: "conf-2"},
		})
	removed := readbackURI(t, "evidence/contract-1/retracted", "contract-1")
	live := readbackURI(t, "evidence/contract-1/live", "contract-1")
	require.NoError(t, contract.RemoveEvidence(removed))
	require.NoError(t, contract.Submit(contractMember(t, "player-1")))

	// Act — approve materializes the staged credits.
	_, err := contract.Approve()

	// Assert — the retraction endures past adjudication.
	require.NoError(t, err)
	require.True(t, contract.EvidenceRemoved(removed))
	require.False(t, contract.EvidenceRemoved(live))
}

// TEST-0081-DOM-001b: rejection drains pending credits entirely — the
// durable retraction set is the only record left and still denies the
// reference.
func TestRemoveEvidence_SurvivesRejection(t *testing.T) {
	// Arrange
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{
			{RecipientID: "player-1", MediaURI: "evidence/contract-1/retracted", ConfirmationID: "conf-1"},
			{RecipientID: "player-1", MediaURI: "evidence/contract-1/live", ConfirmationID: "conf-2"},
		})
	removed := readbackURI(t, "evidence/contract-1/retracted", "contract-1")
	require.NoError(t, contract.RemoveEvidence(removed))
	require.NoError(t, contract.Submit(contractMember(t, "player-1")))

	// Act
	require.NoError(t, contract.Reject())

	// Assert — pending credits are gone; the retraction record remains.
	require.Empty(t, contract.PendingCredits())
	require.True(t, contract.EvidenceRemoved(removed))
}

// TEST-0081-DOM-002: the persisted retraction set round-trips through the
// restore path mapToContract uses, so a reloaded contract still denies the
// retracted reference.
func TestRemoveEvidence_RestoredContractStaysRetracted(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, contract.RemoveEvidence(uri))

	// Act — simulate the persistence round-trip.
	reloaded := domain.NewMissionContractFromState("contract-1", contract.Offer,
		contract.Roster(), contract.State, true, "", "season-1", contract.Confirmations(), nil, nil)
	reloaded.RestoreRetractedEvidence(contract.RetractedEvidence())

	// Assert
	require.True(t, reloaded.EvidenceRemoved(uri))
	require.False(t, reloaded.CanReadOwnEvidence(contractMember(t, "player-1"), uri))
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
