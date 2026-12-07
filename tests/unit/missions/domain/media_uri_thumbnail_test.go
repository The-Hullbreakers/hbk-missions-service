package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0085-DOM-001: the thumbnail reference is the parent reference plus
// the .thumb suffix — still a valid single-segment object under the same
// contract prefix, so it passes NewMediaURI itself.
func TestMediaURI_ThumbnailDerivesThumbKey(t *testing.T) {
	uri, err := domain.NewMediaURI("evidence/contract-1/abc-123", "contract-1")
	require.NoError(t, err)

	thumb := uri.Thumbnail()

	require.Equal(t, "evidence/contract-1/abc-123.thumb", string(thumb))
	reparsed, err := domain.NewMediaURI(string(thumb), "contract-1")
	require.NoError(t, err)
	require.Equal(t, thumb, reparsed)
}

// TEST-0085-DOM-002: thumbnail content types are images only — previews
// are never video containers or arbitrary payloads.
func TestAllowedThumbnailType_AcceptsImagesOnly(t *testing.T) {
	for _, contentType := range []string{"image/png", "image/jpeg", "image/webp"} {
		require.True(t, domain.AllowedThumbnailType(contentType), "expected %s to be allowed", contentType)
	}
	for _, contentType := range []string{"", "video/mp4", "application/x-msdownload", "image"} {
		require.False(t, domain.AllowedThumbnailType(contentType), "expected %q to be rejected", contentType)
	}
}

// TEST-0085-DOM-003: the .thumb suffix is reserved for derived thumbnails —
// IsThumbnail reports it so attach boundaries can reject caller-named
// references that would collide with a parent's derived key.
func TestMediaURI_IsThumbnailReportsReservedSuffix(t *testing.T) {
	thumb := readbackURI(t, "evidence/contract-1/abc-123.thumb", "contract-1")
	parent := readbackURI(t, "evidence/contract-1/abc-123", "contract-1")

	require.True(t, thumb.IsThumbnail())
	require.False(t, parent.IsThumbnail())
	require.True(t, parent.Thumbnail().IsThumbnail())
}

// TEST-0085-DOM-004: confirm rejects a .thumb reference — derived
// thumbnail keys are never admissible as evidence media.
func TestConfirmWithMedia_RejectsThumbnailReference(t *testing.T) {
	contract := readbackContract(t)
	thumb := readbackURI(t, "evidence/contract-1/def-456.thumb", "contract-1")
	season := domain.NewSeason("season-1", domain.SeasonStateActive)

	_, err := contract.ConfirmWithMedia("objective-1", "unit-2", thumb, season)

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
}

// TEST-0085-DOM-005: replace rejects a .thumb reference — a retracted
// credit may only reattach a caller-uploaded object, never a derived key.
func TestReplaceEvidence_RejectsThumbnailReference(t *testing.T) {
	contract := replaceableContract(t)
	thumb := readbackURI(t, "evidence/contract-1/def-456.thumb", "contract-1")

	_, err := contract.ReplaceEvidence("objective-1", "unit-1", thumb)

	require.ErrorIs(t, err, domain.ErrEvidenceMediaInvalid)
}

// TEST-0085-DOM-006: restored manifest rows carrying a .thumb reference
// are dropped — derived keys never count as attached evidence even when
// they arrive through persistence rehydration.
func TestRestoreEvidenceMedia_SkipsThumbnailReference(t *testing.T) {
	contract := readbackContract(t)
	thumb := readbackURI(t, "evidence/contract-1/abc-123.thumb", "contract-1")

	contract.RestoreEvidenceMedia([]domain.EvidenceMedia{
		{MediaURI: thumb, ObjectiveID: "objective-1", UnitID: "unit-9", RecipientID: "player-1"},
	})

	for _, entry := range contract.AttachedEvidence() {
		require.NotEqual(t, thumb, entry.MediaURI)
	}
	require.True(t, len(contract.AttachedEvidence()) > 0)
}
