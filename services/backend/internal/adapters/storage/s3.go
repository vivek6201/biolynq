package storage

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ObjectStore abstracts S3-compatible object storage (MinIO in dev, Cloudflare R2 / AWS S3 in prod).
type ObjectStore interface {
	PresignPut(ctx context.Context, key, contentType string, ttl time.Duration) (string, error)
	Delete(ctx context.Context, key string) error
	PublicURL(key string) string
}

// S3Config configures an S3-compatible object storage client.
type S3Config struct {
	Endpoint        string
	PresignEndpoint string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	PublicBaseURL   string
	UsePathStyle    bool
}

// S3Store implements ObjectStore using AWS SDK v2.
type S3Store struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	bucket        string
	publicBaseURL string
}

// NewS3Store constructs an S3-compatible store.
// When PresignEndpoint differs from Endpoint (e.g., Docker "http://minio:9000" vs browser "http://localhost:9000"),
// presigned URLs are signed against PresignEndpoint so browsers can upload directly.
func NewS3Store(cfg S3Config) (*S3Store, error) {
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("s3 bucket is required")
	}
	if cfg.Endpoint == "" {
		return nil, fmt.Errorf("s3 endpoint is required")
	}
	if cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" {
		return nil, fmt.Errorf("s3 credentials are required")
	}

	region := cfg.Region
	if region == "" {
		region = "auto"
	}

	staticCreds := credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, "")

	newClient := func(endpoint string) *s3.Client {
		return s3.New(s3.Options{
			Region:       region,
			BaseEndpoint: aws.String(strings.TrimRight(endpoint, "/")),
			Credentials:  staticCreds,
			UsePathStyle: cfg.UsePathStyle,
		})
	}

	internalClient := newClient(cfg.Endpoint)
	presignTarget := cfg.PresignEndpoint
	if presignTarget == "" {
		presignTarget = cfg.Endpoint
	}
	presignBaseClient := internalClient
	if strings.TrimRight(presignTarget, "/") != strings.TrimRight(cfg.Endpoint, "/") {
		presignBaseClient = newClient(presignTarget)
	}

	publicBase := strings.TrimRight(cfg.PublicBaseURL, "/")
	if publicBase == "" {
		publicBase = fmt.Sprintf("%s/%s", strings.TrimRight(presignTarget, "/"), cfg.Bucket)
	}

	return &S3Store{
		client:        internalClient,
		presignClient: s3.NewPresignClient(presignBaseClient),
		bucket:        cfg.Bucket,
		publicBaseURL: publicBase,
	}, nil
}

// PresignPut returns a short-lived signed PUT URL scoped to the given key and content type.
func (s *S3Store) PresignPut(ctx context.Context, key, contentType string, ttl time.Duration) (string, error) {
	res, err := s.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("presign put object: %w", err)
	}
	return res.URL, nil
}

// Delete removes an object from the bucket.
func (s *S3Store) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("delete object: %w", err)
	}
	return nil
}

// PublicURL builds the browser-facing public URL for a stored object key.
func (s *S3Store) PublicURL(key string) string {
	return fmt.Sprintf("%s/%s", s.publicBaseURL, strings.TrimLeft(key, "/"))
}
