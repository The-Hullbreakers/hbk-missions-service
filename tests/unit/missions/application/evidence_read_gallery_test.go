package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0083-APP-001: a roster member of a team contract reads media staged
// under the team recipient — the member rule is contract-scoped.
func TestRequestEvidenceRead_MemberReadsTeamStagedMedia(t *testing.T) {
	// Arrange — team contract; the staged credit accrues to "team-1".
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer,
		[]string{"player-1", "player-2"}, domain.ContractInProgress, true, "team-1", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "team-1", MediaURI: "evidence/contract-1/abc", ConfirmationID: "conf-1"}})
	store, _ := storedEvidence("contract-1", "abc")
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act
	grant, err := handler.Handle(testIdentity(t, "player-2", nil), "contract-1", "evidence/contract-1/abc")

	// Assert
	require.NoError(t, err)
	require.NotEmpty(t, grant.URL)
}

// TEST-0083-APP-002: attached evidence stays readable once the contract is
// terminal — adjudication does not close the member gallery.
func TestRequestEvidenceRead_MemberReadsCompletedContractMedia(t *testing.T) {
	// Arrange — a COMPLETED contract still carrying its materialized credit.
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractCompleted, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "player-1", MediaURI: "evidence/contract-1/abc", ConfirmationID: "conf-1"}})
	store, _ := storedEvidence("contract-1", "abc")
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act
	grant, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "evidence/contract-1/abc")

	// Assert
	require.NoError(t, err)
	require.NotEmpty(t, grant.URL)
}

// TEST-0083-APP-003: a member probing an unattached contract-prefix object
// keeps the same authorization denial — storage is never consulted.
func TestRequestEvidenceRead_MemberDeniedUnattachedObject(t *testing.T) {
	// Arrange
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer,
		[]string{"player-1", "player-2"}, domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "player-2", MediaURI: "evidence/contract-1/abc", ConfirmationID: "conf-1"}})
	store := &fakeEvidenceStore{existsErr: errors.New("storage must not be consulted")}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act / Assert — the unattached reference is denied like any other.
	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "evidence/contract-1/other")
	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, store.readURI)
}

// TEST-0083-APP-004: a member probing a retracted URI gets the identical
// denial — the manifest no longer attaches it and storage stays untouched.
func TestRequestEvidenceRead_MemberDeniedRetractedURI(t *testing.T) {
	// Arrange — one live and one removed credit on the shared contract.
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer,
		[]string{"player-1", "player-2"}, domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{
			{RecipientID: "player-2", MediaURI: "evidence/contract-1/gone", ConfirmationID: "conf-2", Removed: true},
		})
	contract.RestoreRetractedEvidence([]string{"evidence/contract-1/gone"})
	store := &fakeEvidenceStore{existsErr: errors.New("storage must not be consulted")}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act / Assert
	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "evidence/contract-1/gone")
	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, store.readURI)
}

// TEST-0083-APP-005: reviewer behavior is unchanged — any stored object
// under the contract prefix yields a read grant.
func TestRequestEvidenceRead_ReviewerReadsAttachedMedia(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	store, _ := storedEvidence("contract-1", "abc-123")
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)
	reviewer, err := domain.NewCallerIdentity("ops-1", []string{"moderator"}, nil)
	require.NoError(t, err)

	// Act
	grant, err := handler.Handle(reviewer, "contract-1", "evidence/contract-1/abc-123")

	// Assert
	require.NoError(t, err)
	require.NotEmpty(t, grant.URL)
}
