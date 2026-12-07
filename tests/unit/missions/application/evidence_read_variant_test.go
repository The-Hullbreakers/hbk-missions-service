package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0085-APP-011: a member reads the derived thumbnail of attached
// evidence — the grant targets the .thumb key and media_kind echoes the
// parent's content type.
func TestRequestEvidenceRead_MemberReadsThumbnailVariant(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	store, _ := storedEvidence("contract-1", "abc-123", "abc-123.thumb")
	store.contentTypes["evidence/contract-1/abc-123"] = "image/png"
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act
	grant, err := handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "thumbnail")

	// Assert
	require.NoError(t, err)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123.thumb"), store.readURI)
	require.Equal(t, "image/png", grant.MediaKind)
}

// TEST-0085-APP-012: a member probing the thumbnail of an unattached
// reference gets the identical denial as the original — storage is never
// consulted.
func TestRequestEvidenceRead_MemberDeniedUnattachedThumbnail(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	store := &fakeEvidenceStore{existsErr: errors.New("storage must not be consulted")}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act / Assert
	_, err := handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/other", "thumbnail")
	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, store.readURI)
}

// TEST-0085-APP-013: a member probing the thumbnail of a retracted parent
// gets the identical denial — the manifest gate decides on the parent.
func TestRequestEvidenceRead_MemberDeniedRetractedThumbnail(t *testing.T) {
	// Arrange
	contract := removedMediaContract()
	store := &fakeEvidenceStore{existsErr: errors.New("storage must not be consulted")}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act / Assert
	_, err := handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "thumbnail")
	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, store.readURI)
}

// TEST-0085-APP-014: a reviewer on a retracted parent keeps the retracted
// resolution — the thumbnail variant never bypasses the retraction check.
func TestRequestEvidenceRead_ReviewerDeniedRetractedThumbnail(t *testing.T) {
	// Arrange
	contract := removedMediaContract()
	store, _ := storedEvidence("contract-1", "abc-123.thumb")
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)
	reviewer, err := domain.NewCallerIdentity("ops-1", []string{"moderator"}, nil)
	require.NoError(t, err)

	// Act
	_, err = handler.HandleWithVariant(reviewer, "contract-1",
		"evidence/contract-1/abc-123", "thumbnail")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, store.readURI)
}

// TEST-0085-APP-015: a stored parent whose thumbnail was never uploaded
// resolves ErrEvidenceMediaInvalid so clients fall back to the original.
func TestRequestEvidenceRead_MissingThumbnailRejected(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	store, _ := storedEvidence("contract-1", "abc-123")
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act
	_, err := handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "thumbnail")

	// Assert
	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	require.Empty(t, store.readURI)
}

// TEST-0085-APP-016: an unknown variant is rejected as invalid input
// before the contract is even read.
func TestRequestEvidenceRead_RejectsUnknownVariant(t *testing.T) {
	// Arrange
	handler := application.NewRequestEvidenceReadHandler(
		failingContractStore{}, &fakeEvidenceStore{})

	// Act
	_, err := handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "huge")

	// Assert
	require.ErrorIs(t, err, domain.ErrInvalidEvidenceVariant)
}

// TEST-0085-APP-017: when the parent metadata cannot be read the grant is
// still issued — media_kind is simply omitted.
func TestRequestEvidenceRead_ThumbnailWithoutParentStatOmitsMediaKind(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	store, _ := storedEvidence("contract-1", "abc-123.thumb")
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act
	grant, err := handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "thumbnail")

	// Assert
	require.NoError(t, err)
	require.Empty(t, grant.MediaKind)
}
