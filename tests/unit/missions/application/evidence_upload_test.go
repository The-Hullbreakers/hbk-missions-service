package application_test

import (
	"errors"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

func TestRequestEvidenceUploadHandler_MemberReceivesGrant(t *testing.T) {
	contract := newInProgressContract()
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceUploadHandler(
		fixedContractStore{contract: contract}, store, 50<<20)

	grant, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "image/png", 1024)

	require.NoError(t, err)
	require.False(t, !strings.HasPrefix(string(grant.MediaURI), "evidence/contract-1/"))
	require.False(t, store.uploadCT != "image/png" || store.uploadMax != 50<<20)
}

func TestRequestEvidenceUploadHandler_RejectsNotInProgress(t *testing.T) {
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceUploadHandler(
		fixedContractStore{contract: contract}, store, 50<<20)

	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "image/png", 1024)

	require.ErrorIs(t, err, domain.ErrContractNotInProgress)
	require.Empty(t, store.uploadKey)
}

func TestRequestEvidenceUploadHandler_RejectsOutsider(t *testing.T) {
	contract := newInProgressContract()
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceUploadHandler(
		fixedContractStore{contract: contract}, store, 50<<20)

	_, err := handler.Handle(testIdentity(t, "player-2", nil), "contract-1", "image/png", 1024)

	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, store.uploadKey)
}

func TestRequestEvidenceUploadHandler_RejectsDeclaredOversize(t *testing.T) {
	contract := newInProgressContract()
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceUploadHandler(
		fixedContractStore{contract: contract}, store, 50<<20)

	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "image/png", 60<<20)

	require.ErrorIs(t, err, domain.ErrEvidenceUploadTooLarge)
	require.Empty(t, store.uploadKey)
}

func TestRequestEvidenceUploadHandler_PropagatesStoreError(t *testing.T) {
	handler := application.NewRequestEvidenceUploadHandler(
		failingContractStore{}, &fakeEvidenceStore{}, 50<<20)

	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "image/png", 1024)

	require.Error(t, err)
}

func TestRequestEvidenceUploadHandler_PropagatesPresignError(t *testing.T) {
	contract := newInProgressContract()
	broken := errors.New("presign failed")
	handler := application.NewRequestEvidenceUploadHandler(
		fixedContractStore{contract: contract}, &fakeEvidenceStore{uploadErr: broken}, 50<<20)

	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "image/png", 1024)

	require.ErrorIs(t, err, broken)
}

// TEST-0080-APP-017: without a presigner the upload grant resolves
// ErrEvidenceMediaInvalid instead of panicking — evidence storage is not
// configured in this deployment.
func TestRequestEvidenceUploadHandler_NilPresignerRejected(t *testing.T) {
	// Arrange
	contract := newInProgressContract()
	handler := application.NewRequestEvidenceUploadHandler(
		fixedContractStore{contract: contract}, nil, 50<<20)

	// Act
	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "image/png", 1024)

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
}

func TestRequestEvidenceUploadHandler_RejectsMediaType(t *testing.T) {
	contract := newInProgressContract()
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceUploadHandler(
		fixedContractStore{contract: contract}, store, 50<<20)

	_, err := handler.Handle(testIdentity(t, "player-1", nil), "contract-1", "application/x-msdownload", 1024)

	require.ErrorIs(t, err, domain.ErrMediaTypeNotAllowed)
	require.Empty(t, store.uploadKey)
}
