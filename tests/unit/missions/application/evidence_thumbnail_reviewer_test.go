package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// reviewerIdentity builds a privileged caller who may mint grants like the
// original upload route allows.
func reviewerIdentity(t *testing.T) domain.CallerIdentity {
	t.Helper()
	identity, err := domain.NewCallerIdentity("ops-1", []string{"moderator"}, nil)
	require.NoError(t, err)
	return identity
}

// TEST-0085-APP-105: a reviewer mints a thumbnail grant for any stored
// contract-owned object — upload-url admits privileged callers without a
// manifest gate, and the thumbnail route mirrors it exactly.
func TestRequestEvidenceThumbnailHandler_ReviewerSkipsManifest(t *testing.T) {
	store, _ := storedEvidence("contract-1", "unattached")
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: newInProgressContract()}, store, store)

	grant, err := handler.Handle(reviewerIdentity(t), "contract-1",
		"evidence/contract-1/unattached", "image/webp", 4096)

	require.NoError(t, err)
	require.Equal(t, domain.MediaURI("evidence/contract-1/unattached.thumb"), grant.MediaURI)
	require.Equal(t, "evidence/contract-1/unattached.thumb", store.uploadKey)
}

// TEST-0085-APP-106: even a reviewer cannot thumbnail a phantom object —
// the existence gate applies to every caller.
func TestRequestEvidenceThumbnailHandler_ReviewerDeniedPhantom(t *testing.T) {
	store := &fakeEvidenceStore{}
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: newInProgressContract()}, store, store)

	_, err := handler.Handle(reviewerIdentity(t), "contract-1",
		"evidence/contract-1/ghost", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-107: a reviewer requesting a thumbnail for retracted media
// gets the invalid-media resolution — retraction state applies to
// privileged callers while staying invisible to members.
func TestRequestEvidenceThumbnailHandler_ReviewerDeniedRetracted(t *testing.T) {
	store, _ := storedEvidence("contract-1", "abc-123")
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: removedMediaContract()}, store, store)

	_, err := handler.Handle(reviewerIdentity(t), "contract-1",
		"evidence/contract-1/abc-123", "image/webp", 4096)

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, store.uploadKey)
}

// TEST-0085-APP-109: object-store failures propagate unchanged.
func TestRequestEvidenceThumbnailHandler_PropagatesExistsError(t *testing.T) {
	broken := errors.New("head failed")
	handler := application.NewRequestEvidenceThumbnailHandler(
		fixedContractStore{contract: newInProgressContract()},
		&fakeEvidenceStore{existsErr: broken}, &fakeEvidenceStore{})

	_, err := handler.Handle(reviewerIdentity(t), "contract-1",
		"evidence/contract-1/abc-123", "image/webp", 4096)

	require.ErrorIs(t, err, broken)
}
