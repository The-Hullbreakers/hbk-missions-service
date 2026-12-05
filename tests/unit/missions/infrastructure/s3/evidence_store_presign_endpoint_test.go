package s3_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
	infras3 "github.com/hbk/hbk-missions-service/internal/missions/infrastructure/s3"
)

const (
	presignTestBucket   = "hbk-missions-evidence-local"
	presignTestEndpoint = "http://internal.localstack:4566"
	presignTestPublic   = "https://public.example:8443"
)

func newPresignEndpointStore(t *testing.T, publicEndpoint string) *infras3.EvidenceStore {
	t.Helper()
	client, err := infras3.NewS3Client(context.Background(), "us-east-1", presignTestEndpoint)
	require.NoError(t, err)
	return infras3.NewEvidenceStoreForPresignEndpoint(presignTestBucket, client, publicEndpoint)
}

// TEST-PRESIGN-PUBLIC-ENDPOINT-001 — SCN-MCF-PRESIGN-PUBLIC-ENDPOINT:
// when a public media endpoint is configured, upload and read grants are
// presigned against it while the bucket path layout is preserved.
func TestEvidenceStore_PresignUsesConfiguredPublicEndpoint(t *testing.T) {
	store := newPresignEndpointStore(t, presignTestPublic)

	upload, err := store.PresignUpload("evidence/contract-1/object-1", "image/png", 1024)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(upload.URL, presignTestPublic+"/"), "upload_url must use the public endpoint, got %s", upload.URL)
	assert.Contains(t, upload.URL, "/"+presignTestBucket+"/evidence/contract-1/object-1")

	read, err := store.PresignRead(domain.MediaURI("evidence/contract-1/object-1"))
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(read.URL, presignTestPublic+"/"), "download_url must use the public endpoint, got %s", read.URL)
	assert.Contains(t, read.URL, "/"+presignTestBucket+"/evidence/contract-1/object-1")
}

// TEST-PRESIGN-PUBLIC-ENDPOINT-001 — SCN-MCF-PRESIGN-DEFAULT-ENDPOINT:
// without a public endpoint, grants keep the S3 endpoint unchanged.
func TestEvidenceStore_PresignDefaultsToS3Endpoint(t *testing.T) {
	store := newPresignEndpointStore(t, "")

	upload, err := store.PresignUpload("evidence/contract-1/object-1", "image/png", 1024)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(upload.URL, presignTestEndpoint+"/"), "upload_url must keep the S3 endpoint, got %s", upload.URL)

	read, err := store.PresignRead(domain.MediaURI("evidence/contract-1/object-1"))
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(read.URL, presignTestEndpoint+"/"), "download_url must keep the S3 endpoint, got %s", read.URL)
}
