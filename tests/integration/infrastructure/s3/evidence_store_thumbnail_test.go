package s3_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-0085-INF-001: the presigned PUT for a derived .thumb key accepts
// bytes, Exists and Stat see the stored thumbnail, and the presigned GET
// returns them — the real boundary round-trip for the thumbnail flow.
func TestEvidenceStore_ThumbnailRoundTrip(t *testing.T) {
	store, _ := newEvidenceStore(t, "hbk-evidence-test")
	parent, err := domain.NewMediaURI("evidence/contract-t/obj-1", "contract-t")
	require.NoError(t, err)
	key := string(parent.Thumbnail())
	payload := []byte("fake-webp-thumbnail")

	grant, err := store.PresignUpload(key, "image/webp", int64(len(payload)))
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPut, grant.URL, bytes.NewReader(payload))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "image/webp")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	exists, err := store.Exists(parent.Thumbnail())
	require.NoError(t, err)
	require.True(t, exists)

	stat, err := store.Stat(parent.Thumbnail())
	require.NoError(t, err)
	require.True(t, stat.Exists)
	require.Equal(t, "image/webp", stat.ContentType)

	read, err := store.PresignRead(parent.Thumbnail())
	require.NoError(t, err)
	getResp, err := http.Get(read.URL)
	require.NoError(t, err)
	got, err := io.ReadAll(getResp.Body)
	getResp.Body.Close()
	require.NoError(t, err)
	require.Equal(t, payload, got)
}

// TEST-0085-INF-003: the write-once grant signs the S3 conditional-write
// header If-None-Match — it appears in X-Amz-SignedHeaders, so real S3
// requires the client to send it and rejects the PUT with 412 whenever
// the key is already stored, even while the grant is still valid. The
// signed PUT itself round-trips. LocalStack 3.0.2 neither enforces
// signed-header presence nor conditional writes, so store-level
// rejection is proven here by signature coverage, not a second PUT.
func TestEvidenceStore_ThumbnailWriteOnce(t *testing.T) {
	store, _ := newEvidenceStore(t, "hbk-evidence-writeonce")
	key := "evidence/contract-t/obj-once.thumb"
	payload := []byte("fake-webp-thumbnail")

	grant, err := store.PresignUploadOnce(key, "image/webp", int64(len(payload)))
	require.NoError(t, err)

	parsed, err := url.Parse(grant.URL)
	require.NoError(t, err)
	require.Contains(t, parsed.Query().Get("X-Amz-SignedHeaders"), "if-none-match")

	req, err := http.NewRequest(http.MethodPut, grant.URL, bytes.NewReader(payload))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "image/webp")
	req.Header.Set("If-None-Match", "*")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

// TEST-0085-INF-002: Stat reports the object's declared content type and
// resolves a phantom key as Exists=false rather than an error.
func TestEvidenceStore_Stat(t *testing.T) {
	store, client := newEvidenceStore(t, "hbk-evidence-test")
	key := "evidence/contract-t/obj-stat"
	_, err := client.PutObject(context.Background(), &awss3.PutObjectInput{
		Bucket: aws.String("hbk-evidence-test"), Key: &key,
		ContentType: aws.String("video/mp4")})
	require.NoError(t, err)

	stat, err := store.Stat(domain.MediaURI(key))
	require.NoError(t, err)
	require.True(t, stat.Exists)
	require.Equal(t, "video/mp4", stat.ContentType)

	stat, err = store.Stat(domain.MediaURI("evidence/contract-t/never-uploaded"))
	require.NoError(t, err)
	require.False(t, stat.Exists)
	require.Empty(t, stat.ContentType)
}
