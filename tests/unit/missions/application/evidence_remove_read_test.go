package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0080-APP-008: a media reference recorded removed on a pending
// credit grants no read. The reviewer keeps the retracted-media signal
// (ErrEvidenceMediaInvalid) while a member sees the same authorization
// denial as for any media not on their own live credit — the removed
// state is never disclosed before the ownership check.
func TestRequestEvidenceReadHandler_RemovedMediaDenied(t *testing.T) {
	// Arrange — Exists is armed to fail so hitting storage would surface
	// a different error than the expected ones.
	contract := removedMediaContract()
	store := &fakeEvidenceStore{existsErr: errors.New("storage must not be consulted")}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)
	reviewer, err := domain.NewCallerIdentity("ops-1", []string{"moderator"}, nil)
	require.NoError(t, err)

	// Act / Assert — member denied uniformly, reviewer gets the signal.
	_, err = handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "evidence/contract-1/abc-123")
	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	_, err = handler.Handle(reviewer, "contract-1", "evidence/contract-1/abc-123")
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, store.readURI)
}

// TEST-0080-APP-016: without a blob store the read grant resolves
// ErrEvidenceMediaInvalid instead of panicking — the same contract the
// confirm handler applies to a missing evidence port.
func TestRequestEvidenceReadHandler_NilStoreRejected(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, nil)

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "evidence/contract-1/abc-123")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
}

// TEST-0080-APP-009: attached evidence is contract-scoped — a member
// reads media staged under a teammate's recipient — but a retracted
// reference leaves the manifest, so the member still sees the same
// denial as for unattached media: removal state never leaks.
func TestRequestEvidenceReadHandler_RemovedMediaLeavesManifest(t *testing.T) {
	// Arrange — roster mates player-1/player-2; player-2 owns one live and
	// one removed media-backed credit.
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer,
		[]string{"player-1", "player-2"}, domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{
			{RecipientID: "player-2", MediaURI: "evidence/contract-1/live", ConfirmationID: "conf-1"},
			{RecipientID: "player-2", MediaURI: "evidence/contract-1/gone", ConfirmationID: "conf-2", Removed: true},
		})
	contract.RestoreRetractedEvidence([]string{"evidence/contract-1/gone"})
	store := &fakeEvidenceStore{exists: map[string]bool{
		"evidence/contract-1/live": true,
		"evidence/contract-1/gone": true,
	}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)
	member := testIdentity(t, "player-1", nil)

	// Act / Assert — the live reference grants; the retracted one is denied.
	grant, err := handler.Handle(member, "contract-1", "evidence/contract-1/live")
	require.NoError(t, err)
	require.NotEmpty(t, grant.URL)
	_, err = handler.Handle(member, "contract-1", "evidence/contract-1/gone")
	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
}
