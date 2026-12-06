package http_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// TEST-0081-HTTP-001: a repeated removal of already-retracted media is the
// retry path for a failed best-effort blob delete — every referencing
// credit is flagged removed, so the endpoint resolves 204 and the blob is
// gone instead of dead-ending on EVIDENCE_MEDIA_INVALID.
func TestRemoveEvidenceEndpoint_RetriesDeleteForRemovedMedia(t *testing.T) {
	// Arrange — the contract's pending credit already carries removed:true
	// while the blob still exists (the first delete reported a failure).
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newRemovalTestServer(roleSessionFake{playerID: "player-1"}, removedCreditContract(), blobs, &stagedContractWriter{})
	defer server.Close()

	// Act
	resp := deleteEvidence(t, server, "contract-1", "abc")
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	require.False(t, blobs.exists["evidence/contract-1/abc"])
}
