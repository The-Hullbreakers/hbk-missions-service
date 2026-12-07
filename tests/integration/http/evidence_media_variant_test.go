package http_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TEST-0085-HTTP-005: media-url variant=thumbnail issues the grant for
// the derived key and reports the parent's content type as media_kind.
func TestMediaURLEndpoint_ThumbnailVariant(t *testing.T) {
	blobs := &evidenceBlobFake{
		exists:       map[string]bool{"evidence/contract-1/abc": true, "evidence/contract-1/abc.thumb": true},
		contentTypes: map[string]string{"evidence/contract-1/abc": "image/png"},
	}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc","variant":"thumbnail"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Contains(t, body["download_url"], "evidence/contract-1/abc.thumb")
	require.Equal(t, "image/png", body["media_kind"])
}

// TEST-0085-HTTP-006: an unknown variant resolves the BAD_REQUEST
// invalid-input response; a missing thumbnail resolves
// EVIDENCE_MEDIA_INVALID so clients can fall back.
func TestMediaURLEndpoint_VariantRejections(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc","variant":"huge"}`)
	resp.Body.Close()
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	resp = postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc","variant":"thumbnail"}`)
	defer resp.Body.Close()
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Equal(t, "EVIDENCE_MEDIA_INVALID", body["code"])
}

// TEST-0085-HTTP-007: an omitted variant keeps the original response
// shape — no media_kind field is emitted.
func TestMediaURLEndpoint_OriginalOmitsMediaKind(t *testing.T) {
	blobs := &evidenceBlobFake{
		exists:       map[string]bool{"evidence/contract-1/abc": true},
		contentTypes: map[string]string{"evidence/contract-1/abc": "image/png"},
	}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Contains(t, body["download_url"], "evidence/contract-1/abc")
	require.NotContains(t, body, "media_kind")
	require.False(t, strings.HasSuffix(body["download_url"].(string), ".thumb"))
}

// TEST-0085-HTTP-009: an explicit null, empty, or non-string variant is
// rejected — only an absent field defaults to the original media.
func TestMediaURLEndpoint_ExplicitEmptyVariantRejected(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs)
	defer server.Close()

	for _, requestBody := range []string{
		`{"media_uri":"evidence/contract-1/abc","variant":""}`,
		`{"media_uri":"evidence/contract-1/abc","variant":null}`,
		`{"media_uri":"evidence/contract-1/abc","variant":5}`,
	} {
		resp := postTo(t, server,
			"/api/v1/missions/contracts/contract-1/evidence/media-url", requestBody)
		resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode, "body %s", requestBody)
	}
}

// TEST-0085-HTTP-008: a reviewer requesting the thumbnail of a retracted
// parent keeps the retracted resolution — the variant never bypasses the
// retraction check.
func TestMediaURLEndpoint_ReviewerRetractedThumbnail(t *testing.T) {
	contract := removedCreditContract()
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc.thumb": true}}
	server := newMediaTestServer(
		roleSessionFake{playerID: "ops-1", roles: map[string]bool{"moderator": true}}, contract, blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc","variant":"thumbnail"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Equal(t, "EVIDENCE_MEDIA_INVALID", body["code"])
}
