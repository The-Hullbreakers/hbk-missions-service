package http_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// TEST-0085-HTTP-001: the thumbnail-url route issues a 201 grant bound to
// the derived .thumb key under the contract prefix — the member's parent
// is attached contract evidence and stored.
func TestThumbnailURLEndpoint_GrantIssued(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/thumbnail-url",
		`{"media_uri":"evidence/contract-1/abc","content_type":"image/webp","content_length":4096}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var body map[string]string
	err := json.NewDecoder(resp.Body).Decode(&body)
	require.NoError(t, err)
	require.Equal(t, "evidence/contract-1/abc.thumb", body["thumbnail_uri"])
	require.Contains(t, body["upload_url"], "evidence/contract-1/abc.thumb")
}

// TEST-0085-HTTP-002: a non-image thumbnail type is rejected before any
// presign call — the original upload route would still allow video.
func TestThumbnailURLEndpoint_RejectsNonImage(t *testing.T) {
	blobs := &evidenceBlobFake{}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, inProgressContract(), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/thumbnail-url",
		`{"media_uri":"evidence/contract-1/abc","content_type":"video/mp4","content_length":1024}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	require.False(t, blobs.presign, "expected no presign call for non-image thumbnail")
}

// TEST-0085-HTTP-003: a declared thumbnail size above the 512 KiB bound
// resolves the same INVALID_REQUEST mapping the upload route applies.
func TestThumbnailURLEndpoint_RejectsOversize(t *testing.T) {
	blobs := &evidenceBlobFake{}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, inProgressContract(), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/thumbnail-url",
		`{"media_uri":"evidence/contract-1/abc","content_type":"image/webp","content_length":524289}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Equal(t, "INVALID_REQUEST", body["code"])
	require.False(t, blobs.presign)
}

// TEST-0085-HTTP-009: a member requesting a thumbnail for an unattached
// reference is FORBIDDEN — the manifest gate fires before storage so
// members cannot probe contract-prefix keys.
func TestThumbnailURLEndpoint_MemberDeniedUnattached(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/thumbnail-url",
		`{"media_uri":"evidence/contract-1/other","content_type":"image/webp","content_length":1024}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	require.False(t, blobs.presign)
}

// TEST-0085-HTTP-010: attached media with no stored parent object and an
// already-stored thumbnail both resolve EVIDENCE_MEDIA_INVALID — grants
// never mint phantom targets and thumbnails are write-once.
func TestThumbnailURLEndpoint_PhantomAndWriteOnce(t *testing.T) {
	blobs := &evidenceBlobFake{}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs)

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/thumbnail-url",
		`{"media_uri":"evidence/contract-1/abc","content_type":"image/webp","content_length":1024}`)
	resp.Body.Close()
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	server.Close()

	taken := &evidenceBlobFake{exists: map[string]bool{
		"evidence/contract-1/abc": true, "evidence/contract-1/abc.thumb": true}}
	server = newMediaTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), taken)
	defer server.Close()

	resp = postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/thumbnail-url",
		`{"media_uri":"evidence/contract-1/abc","content_type":"image/webp","content_length":1024}`)
	defer resp.Body.Close()
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	require.False(t, taken.presign)
}

// TEST-0085-HTTP-004: a foreign-contract parent reference resolves
// EVIDENCE_MEDIA_INVALID; an outsider resolves FORBIDDEN.
func TestThumbnailURLEndpoint_RejectsForeignAndOutsider(t *testing.T) {
	blobs := &evidenceBlobFake{}
	server := newMediaTestServer(roleSessionFake{playerID: "player-1"}, inProgressContract(), blobs)
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/thumbnail-url",
		`{"media_uri":"evidence/contract-9/abc","content_type":"image/webp","content_length":1024}`)
	resp.Body.Close()
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)

	outsider := newMediaTestServer(roleSessionFake{playerID: "outsider-9"}, inProgressContract(), &evidenceBlobFake{})
	defer outsider.Close()
	resp = postTo(t, outsider,
		"/api/v1/missions/contracts/contract-1/evidence/thumbnail-url",
		`{"media_uri":"evidence/contract-1/abc","content_type":"image/webp","content_length":1024}`)
	resp.Body.Close()
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}
