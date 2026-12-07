package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0085-APP-101: a member requesting a thumbnail for an unattached
// reference is denied before storage is consulted — members cannot probe
// contract-prefix keys through the grant endpoint.
func TestRequestEvidenceThumbnailHandler_MemberDeniedUnattached(t *testing.T) {
	store := &fakeEvidenceStore{existsErr: errors.New("storage must not be consulted")}
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: stagedMediaContract(t)}, store, store)

	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/other", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-102: a member requesting a thumbnail for a retracted
// reference sees the identical denial — retracted media never sits on the
// manifest, so removal state never leaks through this endpoint either.
func TestRequestEvidenceThumbnailHandler_MemberDeniedRetracted(t *testing.T) {
	store := &fakeEvidenceStore{existsErr: errors.New("storage must not be consulted")}
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: removedMediaContract()}, store, store)

	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-103: attached media whose object is absent from storage
// cannot receive a thumbnail grant — a grant must never mint an
// overwrite target for a phantom parent.
func TestRequestEvidenceThumbnailHandler_RejectsMissingParent(t *testing.T) {
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: stagedMediaContract(t)}, store, store)

	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-104: thumbnails are write-once — a stored .thumb key
// rejects a second grant so a teammate cannot overwrite shared-media
// thumbnails.
func TestRequestEvidenceThumbnailHandler_RejectsExistingThumbnail(t *testing.T) {
	store, _ := storedEvidence("contract-1", "abc-123", "abc-123.thumb")
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: stagedMediaContract(t)}, store, store)

	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-108: a .thumb reference is not a valid parent — derived
// keys are never thumbnail parents, so thumb-of-thumb keys cannot form.
func TestRequestEvidenceThumbnailHandler_RejectsThumbnailParent(t *testing.T) {
	store, _ := storedEvidence("contract-1", "abc-123", "abc-123.thumb")
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: newInProgressContract()}, store, store)

	_, err := handler.Handle(reviewerIdentity(t), "contract-1",
		"evidence/contract-1/abc-123.thumb", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-010: the thumbnail grant is issued through the write-once
// presign path — S3 itself rejects a second PUT even while the grant is
// still valid, so the application existence check is not the only guard.
func TestRequestEvidenceThumbnailHandler_GrantIsWriteOnce(t *testing.T) {
	contract := stagedMediaContract(t)
	store, _ := storedEvidence("contract-1", "abc-123")
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: contract}, store, store)

	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "image/webp", 4096)

	require.NoError(t, err)
	require.True(t, store.presignedOnce)
}

// TEST-0085-APP-110: without an object reader the grant resolves
// ErrEvidenceMediaInvalid — evidence storage is not configured.
func TestRequestEvidenceThumbnailHandler_NilObjectsRejected(t *testing.T) {
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: stagedMediaContract(t)}, nil, &fakeEvidenceStore{})

	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
}
