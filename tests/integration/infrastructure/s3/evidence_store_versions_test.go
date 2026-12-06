package s3_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/stretchr/testify/require"

	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// TEST-INF-MCF-018-001: on a versioned bucket a successful Delete hides the
// current object behind a delete marker and retains the bytes as a
// noncurrent version — the bucket lifecycle must bound that retention, and
// the test inspects version state rather than only HEAD existence.
func TestEvidenceStore_DeleteLeavesBoundedNoncurrentRetention(t *testing.T) {
	// Arrange — dedicated bucket with versioning enabled, matching production.
	bucket := "hbk-evidence-versions-test"
	store, client := newEvidenceStore(t, bucket)
	ctx := context.Background()
	_, err := client.PutBucketVersioning(ctx, &awss3.PutBucketVersioningInput{
		Bucket: aws.String(bucket),
		VersioningConfiguration: &types.VersioningConfiguration{
			Status: types.BucketVersioningStatusEnabled,
		},
	})
	require.NoError(t, err)

	key := "evidence/contract-x/obj-versioned"
	_, err = client.PutObject(ctx, &awss3.PutObjectInput{
		Bucket: aws.String(bucket), Key: aws.String(key),
		Body: bytes.NewReader([]byte("evidence-bytes")),
	})
	require.NoError(t, err)

	// Act
	require.NoError(t, store.Delete(domain.MediaURI(key)))

	// Assert — ordinary existence is gone but the versioned store retains a
	// delete marker and the superseded noncurrent version.
	exists, err := store.Exists(domain.MediaURI(key))
	require.NoError(t, err)
	require.False(t, exists)

	versions, err := client.ListObjectVersions(ctx, &awss3.ListObjectVersionsInput{
		Bucket: aws.String(bucket), Prefix: aws.String(key),
	})
	require.NoError(t, err)
	require.NotEmpty(t, versions.Versions, "the deleted bytes must remain as a noncurrent version")
	require.NotEmpty(t, versions.DeleteMarkers, "delete must leave a delete marker on a versioned bucket")

	// The bounded retention itself is a deployment property: the
	// expire-evidence lifecycle rule in template.yaml must carry
	// NoncurrentVersionExpiration (asserted by the workflow contract test),
	// because without it these noncurrent bytes accumulate forever.
}
