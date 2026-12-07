// Package s3 provides the AWS S3 adapter for evidence blob ports.
// Objects live in a private bucket; access flows only through short-lived
// presigned URLs bound to the exact key and content type.
package s3

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

const (
	uploadGrantTTL = 5 * time.Minute
	readGrantTTL   = 15 * time.Minute
)

// EvidenceStore implements EvidenceUploadPresigner and EvidenceObjectReader
// against a private S3 bucket.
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
// NewEvidenceStore, but signs presigned grants against endpointURL when it
// is non-empty — for example a browser-reachable gateway in front of a
// plain-HTTP S3 endpoint. Server-side operations always use the provided
// client; an empty endpointURL preserves NewEvidenceStore behavior.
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

// PresignUpload returns a presigned PUT URL bound to the server-generated
// key and the declared content type, valid for five minutes.
func (s *EvidenceStore) PresignUpload(key, contentType string, _ int64) (application.UploadGrant, error) {
	out, err := s.presign.PresignPutObject(context.Background(), &awss3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, awss3.WithPresignExpires(uploadGrantTTL))
	if err != nil {
		return application.UploadGrant{}, fmt.Errorf("failed to presign evidence upload: %w", err)
	}
	return application.UploadGrant{URL: out.URL, MediaURI: domain.MediaURI(key)}, nil
}

// Exists reports whether the referenced object is stored in the bucket.
func (s *EvidenceStore) Exists(uri domain.MediaURI) (bool, error) {
	_, err := s.client.HeadObject(context.Background(), &awss3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(string(uri)),
	})
	if err == nil {
		return true, nil
	}
	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		return false, nil
	}
	return false, fmt.Errorf("failed to check evidence object: %w", err)
}

// Stat reports the stored object's metadata — the content type carried on
// derived-variant read grants. A phantom key resolves Exists=false, not an
// error.
func (s *EvidenceStore) Stat(uri domain.MediaURI) (application.ObjectStat, error) {
	out, err := s.client.HeadObject(context.Background(), &awss3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(string(uri)),
	})
	if err == nil {
		return application.ObjectStat{Exists: true, ContentType: aws.ToString(out.ContentType)}, nil
	}
	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		return application.ObjectStat{}, nil
	}
	return application.ObjectStat{}, fmt.Errorf("failed to stat evidence object: %w", err)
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

// PresignRead returns a presigned GET URL for the stored object, valid for
// fifteen minutes.
func (s *EvidenceStore) PresignRead(uri domain.MediaURI) (application.ReadGrant, error) {
	out, err := s.presign.PresignGetObject(context.Background(), &awss3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(string(uri)),
	}, awss3.WithPresignExpires(readGrantTTL))
	if err != nil {
		return application.ReadGrant{}, fmt.Errorf("failed to presign evidence read: %w", err)
	}
	return application.ReadGrant{URL: out.URL}, nil
}
