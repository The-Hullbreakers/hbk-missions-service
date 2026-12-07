package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0085-APP-018: storage failures on the thumbnail path propagate
// unchanged — a failed existence probe or read presign still fails the
// grant — while a failed parent-metadata stat only omits media_kind.
func TestRequestEvidenceRead_ThumbnailStorageFailuresPropagate(t *testing.T) {
	// Arrange — Stat fails on the parent: the grant still issues.
	contract := stagedMediaContract(t)
	broken := errors.New("storage unavailable")
	statBroken := &fakeEvidenceStore{
		exists:       map[string]bool{"evidence/contract-1/abc-123.thumb": true},
		contentTypes: map[string]string{}, statErr: broken}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, statBroken)

	grant, err := handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "thumbnail")
	require.NoError(t, err)
	require.Empty(t, grant.MediaKind)

	// Arrange — Exists fails on the thumbnail key.
	existsBroken := &fakeEvidenceStore{existsErr: broken}
	handler = application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, existsBroken)
	_, err = handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "thumbnail")
	require.ErrorIs(t, err, broken)
}

// TEST-0085-APP-019: a store without the statter port still issues the
// thumbnail grant — media_kind is optional metadata.
func TestRequestEvidenceRead_ThumbnailWithoutStatterOmitsMediaKind(t *testing.T) {
	// Arrange — readOnlyStore has no Stat method.
	contract := stagedMediaContract(t)
	store := &readOnlyStore{exists: map[string]bool{"evidence/contract-1/abc-123.thumb": true}}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act
	grant, err := handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "thumbnail")

	// Assert
	require.NoError(t, err)
	require.NotEmpty(t, grant.URL)
	require.Empty(t, grant.MediaKind)
}

// TEST-0085-APP-025: a reviewer naming the derived .thumb key as
// media_uri is rejected — retraction and existence must evaluate the
// parent reference, never the derived key itself.
func TestRequestEvidenceRead_ReviewerRejectsThumbnailKeyAsMediaURI(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	store, _ := storedEvidence("contract-1", "abc-123", "abc-123.thumb")
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)
	reviewer, err := domain.NewCallerIdentity("ops-1", []string{"moderator"}, nil)
	require.NoError(t, err)

	// Act / Assert — both variants reject the derived key as a parent.
	for _, variant := range []string{"", "thumbnail"} {
		_, err = handler.HandleWithVariant(reviewer, "contract-1",
			"evidence/contract-1/abc-123.thumb", variant)
		require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
	}
	require.Empty(t, store.readURI)
}

// TEST-0085-APP-026: a member naming the .thumb key keeps the identical
// manifest-gate denial — the reserved suffix never reaches storage.
func TestRequestEvidenceRead_MemberDeniedThumbnailKeyAsMediaURI(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	store, _ := storedEvidence("contract-1", "abc-123", "abc-123.thumb")
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act
	_, err := handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123.thumb", "")

	// Assert
	require.ErrorIs(t, err, domain.ErrCallerNotAuthorized)
	require.Empty(t, store.readURI)
}

// TEST-0085-APP-027: when the parent metadata lookup itself fails the
// grant is still issued — media_kind is simply omitted, per the read
// grant contract.
func TestRequestEvidenceRead_ThumbnailStatErrorOmitsMediaKind(t *testing.T) {
	// Arrange
	contract := stagedMediaContract(t)
	store, _ := storedEvidence("contract-1", "abc-123.thumb")
	store.statErr = errors.New("head failed")
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, store)

	// Act
	grant, err := handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "thumbnail")

	// Assert
	require.NoError(t, err)
	require.Empty(t, grant.MediaKind)
	require.Equal(t, domain.MediaURI("evidence/contract-1/abc-123.thumb"), store.readURI)
}

// readOnlyStore is an EvidenceObjectReader double with no Stat method.
type readOnlyStore struct{ exists map[string]bool }

func (s *readOnlyStore) Exists(uri domain.MediaURI) (bool, error) {
	return s.exists[string(uri)], nil
}

func (s *readOnlyStore) PresignRead(uri domain.MediaURI) (application.ReadGrant, error) {
	return application.ReadGrant{URL: "https://signed.example/read"}, nil
}
