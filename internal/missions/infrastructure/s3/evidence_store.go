// Package s3 provides the AWS S3 adapter for evidence blob ports.
// Objects live in a private bucket; access flows only through short-lived
// presigned URLs bound to the exact key and content type.
package s3

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

// EvidenceStore implements the evidence blob ports against a private S3
// bucket.
type EvidenceStore struct {
	bucket  string
	client  *awss3.Client
	presign *awss3.PresignClient
}

// NewEvidenceStore creates the adapter for the given bucket and client.
func NewEvidenceStore(bucket string, client *awss3.Client) *EvidenceStore {
	return &EvidenceStore{
		bucket:  bucket,
		client:  client,
		presign: awss3.NewPresignClient(client),
	}
}

// NewEvidenceStoreForPresignEndpoint creates the adapter like
// NewEvidenceStore, but signs grants against endpointURL when non-empty —
// for example a browser-reachable gateway in front of a plain-HTTP S3
// endpoint. Server-side operations always use the provided client.
func NewEvidenceStoreForPresignEndpoint(bucket string, client *awss3.Client, endpointURL string) *EvidenceStore {
	if endpointURL == "" {
		return NewEvidenceStore(bucket, client)
	}
	options := client.Options()
	options.BaseEndpoint = aws.String(endpointURL)
	return &EvidenceStore{
		bucket:  bucket,
		client:  client,
		presign: awss3.NewPresignClient(awss3.New(options)),
	}
}

// Exists reports whether the referenced object is stored in the bucket.
func (s *EvidenceStore) Exists(uri domain.MediaURI) (bool, error) {
	out, err := s.headObject(uri)
	if err != nil {
		return false, err
	}
	return out != nil, nil
}

// Stat reports the stored object's metadata for derived-variant read
// grants. A phantom key resolves Exists=false, not an error.
func (s *EvidenceStore) Stat(uri domain.MediaURI) (application.ObjectStat, error) {
	out, err := s.headObject(uri)
	if err != nil || out == nil {
		return application.ObjectStat{}, err
	}
	return application.ObjectStat{Exists: true, ContentType: aws.ToString(out.ContentType)}, nil
}

// headObject probes object metadata; a phantom key resolves (nil, nil).
func (s *EvidenceStore) headObject(uri domain.MediaURI) (*awss3.HeadObjectOutput, error) {
	out, err := s.client.HeadObject(context.Background(), &awss3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(string(uri)),
	})
	if err == nil {
		return out, nil
	}
	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		return nil, nil
	}
	return nil, fmt.Errorf("failed to check evidence object: %w", err)
}

// Delete removes the referenced object from the bucket. S3 deletes are
// idempotent — a missing key resolves as success.
func (s *EvidenceStore) Delete(uri domain.MediaURI) error {
	_, err := s.client.DeleteObject(context.Background(), &awss3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(string(uri)),
	})
	if err == nil {
		return nil
	}
	var notFound *types.NotFound
	var noSuchKey *types.NoSuchKey
	if errors.As(err, &notFound) || errors.As(err, &noSuchKey) {
		return nil
	}
	return fmt.Errorf("failed to delete evidence object: %w", err)
}
