package http_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0080-HTTP-001: a roster member removes staged media — 204, the blob
// is deleted, and the persisted credit keeps the reference with removed set.
func TestRemoveEvidenceEndpoint_MemberRemoves(t *testing.T) {
	// Arrange
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	writer := &stagedContractWriter{}
	server := newRemovalTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs, writer)
	defer server.Close()

	// Act
	resp := deleteEvidence(t, server, "contract-1", "abc")
	defer resp.Body.Close()

	// Assert
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	require.False(t, blobs.exists["evidence/contract-1/abc"])
	require.True(t, writer.saved.PendingCredits()[0].Removed)
}

// TEST-0080-HTTP-002: an outsider without a privileged role is denied.
func TestRemoveEvidenceEndpoint_OutsiderDenied(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newRemovalTestServer(roleSessionFake{playerID: "player-9"}, stagedMediaContract(t), blobs, &stagedContractWriter{})
	defer server.Close()

	resp := deleteEvidence(t, server, "contract-1", "abc")
	defer resp.Body.Close()

	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}

// TEST-0080-HTTP-003: a non-in-progress contract resolves 422.
func TestRemoveEvidenceEndpoint_NotInProgress(t *testing.T) {
	contract := stagedMediaContract(t)
	member, _ := domain.NewCallerIdentity("player-1", nil, nil)
	require.NoError(t, contract.Submit(member))
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newRemovalTestServer(roleSessionFake{playerID: "player-1"}, contract, blobs, &stagedContractWriter{})
	defer server.Close()

	resp := deleteEvidence(t, server, "contract-1", "abc")
	defer resp.Body.Close()

	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Equal(t, "CONTRACT_NOT_IN_PROGRESS", body["code"])
}

// TEST-0080-HTTP-004: an uploaded object no pending credit references — an
// upload never confirmed — is still retractable: 204 and the blob is gone,
// with no credit flagged and nothing persisted.
func TestRemoveEvidenceEndpoint_UnstagedUploadRemoved(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/ghost": true}}
	writer := &stagedContractWriter{}
	server := newRemovalTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs, writer)
	defer server.Close()

	resp := deleteEvidence(t, server, "contract-1", "ghost")
	defer resp.Body.Close()

	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	require.False(t, blobs.exists["evidence/contract-1/ghost"])
	require.Nil(t, writer.saved, "no credit changed — nothing persists")
}

// TEST-0080-HTTP-004b: an object that exists neither on a pending credit
// nor in storage resolves 422.
func TestRemoveEvidenceEndpoint_MissingObjectRejected(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{}}
	server := newRemovalTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs, &stagedContractWriter{})
	defer server.Close()

	resp := deleteEvidence(t, server, "contract-1", "ghost")
	defer resp.Body.Close()

	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Equal(t, "EVIDENCE_MEDIA_INVALID", body["code"])
}

// TEST-0080-HTTP-005: a repeated removal resolves 422 — not idempotent.
func TestRemoveEvidenceEndpoint_SecondDeleteRejected(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newRemovalTestServer(roleSessionFake{playerID: "player-1"}, stagedMediaContract(t), blobs, &stagedContractWriter{})
	defer server.Close()

	first := deleteEvidence(t, server, "contract-1", "abc")
	first.Body.Close()
	resp := deleteEvidence(t, server, "contract-1", "abc")
	defer resp.Body.Close()

	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Equal(t, "EVIDENCE_MEDIA_INVALID", body["code"])
}

// TEST-0080-HTTP-006: a member gets the same 403 for media not on their
// own live credit whether the credit is live or removed — the member
// path checks ownership first so removal state never leaks.
func TestMediaURLEndpoint_RemovedMediaMemberDenied(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newRemovalTestServer(roleSessionFake{playerID: "player-1"}, removedCreditContract(), blobs, &stagedContractWriter{})
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Equal(t, "FORBIDDEN", body["code"])
}

// TEST-0080-HTTP-007: a reviewer still sees the retracted-media signal —
// removed media resolves 422 EVIDENCE_MEDIA_INVALID on the read grant.
func TestMediaURLEndpoint_RemovedMediaReviewerDenied(t *testing.T) {
	blobs := &evidenceBlobFake{exists: map[string]bool{"evidence/contract-1/abc": true}}
	server := newRemovalTestServer(
		roleSessionFake{playerID: "ops-1", roles: map[string]bool{"moderator": true}},
		removedCreditContract(), blobs, &stagedContractWriter{})
	defer server.Close()

	resp := postTo(t, server,
		"/api/v1/missions/contracts/contract-1/evidence/media-url",
		`{"media_uri":"evidence/contract-1/abc"}`)
	defer resp.Body.Close()

	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	require.Equal(t, "EVIDENCE_MEDIA_INVALID", body["code"])
}
