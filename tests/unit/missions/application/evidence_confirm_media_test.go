package application_test

import (
	"github.com/stretchr/testify/require"
	"testing"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0063-APP-001: an empty media reference is rejected before any media
// validation or persistence — evidence is required for every confirmation.
func TestConfirmObjectiveHandler_WithMedia_RequiresMedia(t *testing.T) {
	// Arrange
	contract := newInProgressContract()
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	writer := &atomicWriter{}
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-1/abc-123": true}}
	handler := application.NewConfirmObjectiveHandlerWithEvidence(
		fixedContractStore{contract: contract}, writer,
		fixedSeasonStore{season: season}, store)

	// Act
	_, err := handler.HandleWithMedia(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-1", "", "season-1")

	// Assert
	require.ErrorIs(t, err, domain.ErrContractEvidenceRequired)
	require.Equal(t, 0, writer.calls)
}

func TestConfirmObjectiveHandler_WithMedia_StoresReference(t *testing.T) {
	contract := newInProgressContract()
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	writer := &atomicWriter{}
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-1/abc-123": true}}
	handler := application.NewConfirmObjectiveHandlerWithEvidence(
		fixedContractStore{contract: contract}, writer,
		fixedSeasonStore{season: season}, store)

	credit, err := handler.HandleWithMedia(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "target-1", "evidence/contract-1/abc-123", "season-1")

	require.NoError(t, err)
	require.Equal(t, "evidence/contract-1/abc-123", string(credit.MediaURI))
	require.Equal(t, "evidence/contract-1/abc-123", string(writer.credit.MediaURI))
}

// TEST-0080-APP-015: a media reference already flagged removed on a pending
// credit cannot be re-staged — even while the orphaned blob still exists in
// storage after a failed best-effort delete.
func TestConfirmObjectiveHandler_WithMedia_RejectsRemovedMedia(t *testing.T) {
	// Arrange — the staged credit's media was retracted; the blob fake still
	// reports the object as stored (the orphaned-delete case).
	contract := stagedMediaContract(t)
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	removed, err := domain.NewMediaURI("evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, err)
	require.NoError(t, contract.RemoveEvidence(removed))
	writer := &atomicWriter{}
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-1/abc-123": true}}
	handler := application.NewConfirmObjectiveHandlerWithEvidence(
		fixedContractStore{contract: contract}, writer,
		fixedSeasonStore{season: season}, store)

	// Act
	_, err = handler.HandleWithMedia(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "unit-2", "evidence/contract-1/abc-123", "season-1")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Equal(t, 0, writer.calls)
}

func TestConfirmObjectiveHandler_WithMedia_PhantomRejected(t *testing.T) {
	contract := newInProgressContract()
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	writer := &atomicWriter{}
	store := &fakeEvidenceStore{exists: map[string]bool{}}
	handler := application.NewConfirmObjectiveHandlerWithEvidence(
		fixedContractStore{contract: contract}, writer,
		fixedSeasonStore{season: season}, store)

	_, err := handler.HandleWithMedia(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "target-1", "evidence/contract-1/missing", "season-1")

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Equal(t, 0, writer.calls)
}

func TestConfirmObjectiveHandler_WithMedia_ForeignRejected(t *testing.T) {
	contract := newInProgressContract()
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	writer := &atomicWriter{}
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-2/x": true}}
	handler := application.NewConfirmObjectiveHandlerWithEvidence(
		fixedContractStore{contract: contract}, writer,
		fixedSeasonStore{season: season}, store)

	_, err := handler.HandleWithMedia(testIdentity(t, "player-1", nil),
		"contract-1", "objective-1", "target-1", "evidence/contract-2/x", "season-1")

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Equal(t, 0, writer.calls)
}

// stagedMediaContract returns an IN_PROGRESS contract whose pending credit
// records the media reference under the roster member's recipient.
func stagedMediaContract(t *testing.T) *domain.MissionContract {
	t.Helper()
	contract := newInProgressContract()
	season := domain.NewSeason("season-1", domain.SeasonStateActive)
	media, err := domain.NewMediaURI("evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, err)
	_, err = contract.ConfirmWithMedia("objective-1", "unit-1", media, season)
	require.NoError(t, err)
	return contract
}

func TestRequestEvidenceReadHandler_ModeratorGetsGrant(t *testing.T) {
	contract := newInProgressContract()
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-1/abc-123": true}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)
	reviewer, err := domain.NewCallerIdentity("ops-1", []string{"moderator"}, nil)
	require.NoError(t, err)

	grant, err := handler.Handle(reviewer, "contract-1", "evidence/contract-1/abc-123")

	require.NoError(t, err)
	require.NotEmpty(t, grant.URL)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123"), store.readURI)
}

// TEST-0078-APP-001: a member may read back media recorded on a pending
// credit staged under their own recipient; every other member request is
// denied.
func TestRequestEvidenceReadHandler_MemberReadsOwnStagedMedia(t *testing.T) {
	contract := stagedMediaContract(t)
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-1/abc-123": true}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	grant, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "evidence/contract-1/abc-123")

	require.NoError(t, err)
	require.NotEmpty(t, grant.URL)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123"), store.readURI)
}

// A member is still denied when no pending credit staged under their own
// recipient records the reference — including stored objects never staged.
func TestRequestEvidenceReadHandler_MemberDenied(t *testing.T) {
	contract := newInProgressContract()
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-1/abc-123": true}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "evidence/contract-1/abc-123")

	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, store.readURI)
}

// The staged-credit gate runs before the existence check: a member probing a
// contract-prefix object that was never staged to them is denied without
// learning whether the object exists.
func TestRequestEvidenceReadHandler_MemberDeniedUnstagedPhantom(t *testing.T) {
	contract := stagedMediaContract(t)
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, &fakeEvidenceStore{exists: map[string]bool{}})

	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "evidence/contract-1/ghost")

	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
}

// Attached evidence is contract-scoped: a credit staged under another
// recipient is still attached media the roster member may read.
func TestRequestEvidenceReadHandler_MemberReadsOtherRecipientMedia(t *testing.T) {
	// Arrange — the only staged credit belongs to another recipient.
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "player-2", MediaURI: "evidence/contract-1/abc-123", ConfirmationID: "conf-1"}})
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-1/abc-123": true}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act
	grant, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "evidence/contract-1/abc-123")

	// Assert
	require.NoError(t, err)
	require.NotEmpty(t, grant.URL)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123"), store.readURI)
}

// Team credits stage under the team recipient but the media is attached
// to the shared contract — a team member may read it.
func TestRequestEvidenceReadHandler_TeamMemberReadsTeamMedia(t *testing.T) {
	// Arrange
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1", "player-2"},
		domain.ContractInProgress, true, "team-1", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "team-1", MediaURI: "evidence/contract-1/abc-123", ConfirmationID: "conf-1"}})
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-1/abc-123": true}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act
	grant, err := handler.Handle(testIdentity(t, "player-2", nil), "contract-1", "evidence/contract-1/abc-123")

	// Assert
	require.NoError(t, err)
	require.NotEmpty(t, grant.URL)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123"), store.readURI)
}

func TestRequestEvidenceReadHandler_MemberReadsAfterAdjudication(t *testing.T) {
	// Arrange — approval materializes the staged credit; the attached
	// evidence stays readable as contract history.
	contract := stagedMediaContract(t)
	member := testIdentity(t, "player-1", nil)
	require.NoError(t, contract.Submit(member))
	_, err := contract.Approve()
	require.NoError(t, err)
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-1/abc-123": true}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act
	grant, err := handler.Handle(member, "contract-1", "evidence/contract-1/abc-123")

	// Assert
	require.NoError(t, err)
	require.NotEmpty(t, grant.URL)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123"), store.readURI)
}

func TestRequestEvidenceReadHandler_MemberForeignURIRejected(t *testing.T) {
	contract := stagedMediaContract(t)
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-2/x": true}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "evidence/contract-2/x")

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, store.readURI)
}

func TestRequestEvidenceReadHandler_MemberMissingObjectRejected(t *testing.T) {
	// Arrange — the staged reference resolves to no stored object.
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContractFromState("contract-1", offer, []string{"player-1"},
		domain.ContractInProgress, true, "", "season-1", nil, nil,
		[]domain.MeritCredit{{RecipientID: "player-1", MediaURI: "evidence/contract-1/ghost", ConfirmationID: "conf-1"}})
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, &fakeEvidenceStore{exists: map[string]bool{}})

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "evidence/contract-1/ghost")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
}

func TestRequestEvidenceReadHandler_OutsiderDenied(t *testing.T) {
	contract := stagedMediaContract(t)
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-1/abc-123": true}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	_, err := handler.Handle(testIdentity(t, "player-9", nil), "contract-1", "evidence/contract-1/abc-123")

	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, store.readURI)
}

func TestRequestEvidenceReadHandler_ReviewerReadsUnstagedMedia(t *testing.T) {
	// Arrange — reviewers keep reading any stored contract media, staged or not.
	contract := newInProgressContract()
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-1/abc-123": true}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)
	reviewer, err := domain.NewCallerIdentity("ops-1", []string{"admin"}, nil)
	require.NoError(t, err)

	// Act
	grant, err := handler.Handle(reviewer, "contract-1", "evidence/contract-1/abc-123")

	// Assert
	require.NoError(t, err)
	require.NotEmpty(t, grant.URL)
}

func TestRequestEvidenceReadHandler_ForeignURIRejected(t *testing.T) {
	contract := newInProgressContract()
	store := &fakeEvidenceStore{exists: map[string]bool{"evidence/contract-2/x": true}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)
	reviewer, err := domain.NewCallerIdentity("ops-1", []string{"admin"}, nil)
	require.NoError(t, err)

	_, err = handler.Handle(reviewer, "contract-1", "evidence/contract-2/x")

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
}
