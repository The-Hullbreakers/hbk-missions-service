package application_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0085-APP-018: storage and metadata failures on the thumbnail path
// propagate unchanged.
func TestRequestEvidenceRead_ThumbnailStorageFailuresPropagate(t *testing.T) {
	// Arrange — Exists fails on the thumbnail key; Stat fails on the parent.
	contract := stagedMediaContract(t)
	broken := errors.New("storage unavailable")
	existsBroken := &fakeEvidenceStore{
		exists:       map[string]bool{"evidence/contract-1/abc-123.thumb": true},
		contentTypes: map[string]string{}, statErr: broken}
	handler := application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, existsBroken)

	_, err := handler.HandleWithVariant(testIdentity(t, "player-1", nil),
		"contract-1", "evidence/contract-1/abc-123", "thumbnail")
	require.ErrorIs(t, err, broken)

	statBroken := &fakeEvidenceStore{existsErr: broken}
	handler = application.NewRequestEvidenceReadHandler(
		fixedContractStore{contract: contract}, statBroken)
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

// readOnlyStore is an EvidenceObjectReader double with no Stat method.
type readOnlyStore struct{ exists map[string]bool }

func (s *readOnlyStore) Exists(uri domain.MediaURI) (bool, error) {
	return s.exists[string(uri)], nil
}

func (s *readOnlyStore) PresignRead(uri domain.MediaURI) (application.ReadGrant, error) {
	return application.ReadGrant{URL: "https://signed.example/read"}, nil
}
