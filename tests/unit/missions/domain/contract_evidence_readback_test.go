package domain_test

import (
	"testing"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	"github.com/stretchr/testify/require"
)

// readbackContract builds an IN_PROGRESS solo contract whose staged credit
// records the media reference evidence/contract-1/abc-123 under player-1's
// recipient.
func readbackContract(t *testing.T) *domain.MissionContract {
	t.Helper()
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	freezeTerms(t, contract, domain.NewObjectiveNamed("objective-1", "objective-1", "", "BOUNTY_HUNTING", 100, 0, 0))
	startContract(t, contract)
	media, err := domain.NewMediaURI("evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, err)
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-1", media, season)
	require.NoError(t, err)
	return contract
}

func readbackURI(t *testing.T, raw, contractID string) domain.MediaURI {
	t.Helper()
	uri, err := domain.NewMediaURI(raw, contractID)
	require.NoError(t, err)
	return uri
}

// TEST-0083-DOM-101: an active roster member reads any media attached to
// their contract's evidence — the rule is contract-scoped, not
// recipient-scoped.
func TestCanReadContractEvidence_OwnStagedMedia(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	member := contractMember(t, "player-1")

	// Act / Assert
	require.True(t, contract.CanReadContractEvidence(member, readbackURI(t, "evidence/contract-1/abc-123", "contract-1")))
}

func TestCanReadContractEvidence_UnattachedObjectDenied(t *testing.T) {
	// Arrange — a valid contract-prefix reference that was never staged.
	contract := readbackContract(t)
	member := contractMember(t, "player-1")

	// Act / Assert
	require.False(t, contract.CanReadContractEvidence(member, readbackURI(t, "evidence/contract-1/other", "contract-1")))
}

// TEST-0083-DOM-102: media staged under a teammate's recipient is
// contract-attached evidence — the roster member may read it.
func TestCanReadContractEvidence_TeammateStagedMedia(t *testing.T) {
	// Arrange — the only pending credit is staged under another recipient.
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "player-2", MediaURI: "evidence/contract-1/abc-123", ConfirmationID: "conf-1"}})
	member := contractMember(t, "player-1")

	// Act / Assert
	require.True(t, contract.CanReadContractEvidence(member, readbackURI(t, "evidence/contract-1/abc-123", "contract-1")))
}

func TestCanReadContractEvidence_OutsiderDenied(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	outsider := contractMember(t, "player-2")

	// Act / Assert
	require.False(t, contract.CanReadContractEvidence(outsider, readbackURI(t, "evidence/contract-1/abc-123", "contract-1")))
}

func TestCanReadContractEvidence_DepartedMemberDenied(t *testing.T) {
	// Arrange — the member staged evidence and then left the contract.
	contract := readbackContract(t)
	member := contractMember(t, "player-1")
	require.NoError(t, contract.Leave(member))

	// Act / Assert
	require.False(t, contract.CanReadContractEvidence(member, readbackURI(t, "evidence/contract-1/abc-123", "contract-1")))
}

// TEST-0083-DOM-103: attached evidence stays readable on a terminal
// contract — the manifest is evidence history, not pending work.
func TestCanReadContractEvidence_TerminalContractAllowed(t *testing.T) {
	// Arrange — approval materializes the staged credit.
	contract := readbackContract(t)
	member := contractMember(t, "player-1")
	require.NoError(t, contract.Submit(member))
	_, err := contract.Approve()
	require.NoError(t, err)
	require.Equal(t, domain.ContractCompleted, contract.State)

	// Act / Assert
	require.True(t, contract.CanReadContractEvidence(member, readbackURI(t, "evidence/contract-1/abc-123", "contract-1")))
}

// TEST-0083-DOM-104: a team member reads team-staged evidence — credits
// accrue under the team recipient but the media is attached to the shared
// contract.
func TestCanReadContractEvidence_TeamMemberReadsTeamMedia(t *testing.T) {
	// Arrange
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-2", offer, []string{"player-1", "player-2"},
		domain.ContractInProgress, true, "team-1", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "team-1", MediaURI: "evidence/contract-2/xyz", ConfirmationID: "conf-1"}})
	member := contractMember(t, "player-2")

	// Act / Assert
	require.True(t, contract.CanReadContractEvidence(member, readbackURI(t, "evidence/contract-2/xyz", "contract-2")))
}

func TestCanReadContractEvidence_PendingValidationStillReadable(t *testing.T) {
	// Arrange — submit keeps the attached evidence while a reviewer decides.
	contract := readbackContract(t)
	member := contractMember(t, "player-1")
	require.NoError(t, contract.Submit(member))

	// Act / Assert
	require.True(t, contract.CanReadContractEvidence(member, readbackURI(t, "evidence/contract-1/abc-123", "contract-1")))
}

// TEST-0083-DOM-105: retracted media is never readable — removal drops it
// from the manifest and the durable retraction set guards it too.
func TestCanReadContractEvidence_RetractedDenied(t *testing.T) {
	// Arrange
	contract := readbackContract(t)
	member := contractMember(t, "player-1")
	uri := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, contract.RemoveEvidence(uri))

	// Act / Assert
	require.False(t, contract.CanReadContractEvidence(member, uri))
}
