package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0085-APP-001: an authorized member receives an upload grant bound
// to the derived thumbnail key and the thumbnail size bound — the parent
// is attached contract evidence and stored.
func TestRequestEvidenceThumbnailHandler_MemberReceivesGrant(t *testing.T) {
	contract := stagedMediaContract(t)
	store, _ := storedEvidence("contract-1", "abc-123")
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: contract}, store, store)

	grant, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "image/webp", 4096)

	require.NoError(t, err)
	require.Equal(t, "evidence/contract-1/abc-123.thumb", store.uploadKey)
	require.Equal(t, "image/webp", store.uploadCT)
	require.Equal(t, application.EvidenceThumbnailMaxBytes, store.uploadMax)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123.thumb"), grant.MediaURI)
	require.NotEmpty(t, grant.URL)
}

// TEST-0085-APP-002: a parent reference under a foreign contract prefix
// is rejected before any grant is issued.
func TestRequestEvidenceThumbnailHandler_RejectsForeignMediaURI(t *testing.T) {
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: stagedMediaContract(t)}, store, store)

	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-2/abc", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-003: thumbnails are images only — a video content type is
// rejected even though the original upload grant would allow it.
func TestRequestEvidenceThumbnailHandler_RejectsNonImageType(t *testing.T) {
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: stagedMediaContract(t)}, store, store)

	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "video/mp4", 4096)

	require.ErrorIs(t, err, domain.ErrMediaTypeNotAllowed)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-004: the declared thumbnail size is bounded by the
// thumbnail cap, not the original media bound.
func TestRequestEvidenceThumbnailHandler_RejectsOversize(t *testing.T) {
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: stagedMediaContract(t)}, store, store)

	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "image/webp",
		application.EvidenceThumbnailMaxBytes+1)

	require.ErrorIs(t, err, domain.ErrEvidenceUploadTooLarge)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-005: a caller outside the roster holding no privileged
// role is denied before any grant is issued.
func TestRequestEvidenceThumbnailHandler_RejectsOutsider(t *testing.T) {
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: stagedMediaContract(t)}, store, store)

	_, err := handler.Handle(testIdentity(t, "player-9", nil),
		"contract-1", "evidence/contract-1/abc-123", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-006: like the original upload grant, thumbnails require
// an IN_PROGRESS contract.
func TestRequestEvidenceThumbnailHandler_RejectsNotInProgress(t *testing.T) {
	offer := domain.NewMissionOffer("offer-1", "BOUNTY_HUNTING", "season-1")
	contract := domain.NewMissionContract("contract-1", offer, []string{"player-1"})
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: contract}, store, store)

	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrContractNotInProgress)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-007: without a presigner the grant resolves
// ErrEvidenceMediaInvalid — evidence storage is not configured.
func TestRequestEvidenceThumbnailHandler_NilPresignerRejected(t *testing.T) {
	store, _ := storedEvidence("contract-1", "abc-123")
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: stagedMediaContract(t)}, store, nil)
	reviewer, err := domain.NewCallerIdentity("ops-1", []string{"moderator"}, nil)
	require.NoError(t, err)

	_, err = handler.Handle(reviewer, "contract-1",
		"evidence/contract-1/abc-123", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
}

// TEST-0085-APP-008: contract-store failures propagate unchanged.
func TestRequestEvidenceThumbnailHandler_PropagatesStoreError(t *testing.T) {
	handler := application.NewRequestEvidenceThumbnailHandler(
		failingContractStore{}, &fakeEvidenceStore{}, &fakeEvidenceStore{})

	_, err := handler.Handle(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "image/webp", 4096)

	require.Error(t, err)
}

// TEST-0085-APP-009: presigner failures propagate unchanged.
func TestRequestEvidenceThumbnailHandler_PropagatesPresignError(t *testing.T) {
	broken := errors.New("presign failed")
	store, _ := storedEvidence("contract-1", "abc-123")
	store.uploadErr = broken
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: stagedMediaContract(t)}, store, store)
	reviewer, err := domain.NewCallerIdentity("ops-1", []string{"moderator"}, nil)
	require.NoError(t, err)

	_, err = handler.Handle(reviewer, "contract-1",
		"evidence/contract-1/abc-123", "image/webp", 4096)

	require.ErrorIs(t, err, broken)
}
