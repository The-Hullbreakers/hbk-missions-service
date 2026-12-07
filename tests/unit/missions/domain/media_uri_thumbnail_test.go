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
