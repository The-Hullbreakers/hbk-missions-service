package s3

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
	"github.com/hbk/hbk-missions-service/internal/missions/domain"
)

const (
	uploadGrantTTL = 5 * time.Minute
	readGrantTTL   = 15 * time.Minute
)

// PresignUpload returns a presigned PUT URL bound to the server-generated
// key and the declared content type, valid for five minutes.
func (s *EvidenceStore) PresignUpload(key, contentType string, maxBytes int64) (application.UploadGrant, error) {
	return s.presignPut(key, contentType, false)
}

// PresignUploadOnce returns a presigned PUT URL like PresignUpload, but
// signed with If-None-Match: *. The client must send the header; S3 then
// rejects the write with 412 whenever the key is already stored —
// write-once holds even if the grant outlives the existence check.
func (s *EvidenceStore) PresignUploadOnce(key, contentType string, maxBytes int64) (application.UploadGrant, error) {
	return s.presignPut(key, contentType, true)
}

func (s *EvidenceStore) presignPut(key, contentType string, once bool) (application.UploadGrant, error) {
	input := &awss3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}
	if once {
		input.IfNoneMatch = aws.String("*")
	}
	out, err := s.presign.PresignPutObject(context.Background(), input, awss3.WithPresignExpires(uploadGrantTTL))
	if err != nil {
		return application.UploadGrant{}, fmt.Errorf("failed to presign evidence upload: %w", err)
	}
	return application.UploadGrant{URL: out.URL, MediaURI: domain.MediaURI(key)}, nil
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
