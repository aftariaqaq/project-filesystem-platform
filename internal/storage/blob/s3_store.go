package blob

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const defaultS3Region = "us-east-1"

type Config struct {
	Driver string
	S3     S3Config
}

type S3Config struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
	UseSSL    bool
}

type s3Client interface {
	BucketExists(ctx context.Context, bucket string) (bool, error)
	MakeBucket(ctx context.Context, bucket string) error
	PutObject(ctx context.Context, bucket, objectName string, body io.Reader, size int64, contentType string) error
}

type minioClient struct {
	client *minio.Client
	region string
}

type S3Store struct {
	config          S3Config
	client          s3Client
	ensureBucketErr error
	ensureBucketOne sync.Once
}

func NewStore(cfg Config) (Store, error) {
	switch strings.TrimSpace(strings.ToLower(cfg.Driver)) {
	case "", "memory":
		return NewMemoryStore(), nil
	case "s3", "minio":
		return NewS3Store(cfg.S3)
	default:
		return nil, fmt.Errorf("unsupported blob store driver %q", cfg.Driver)
	}
}

func NewS3Store(cfg S3Config) (*S3Store, error) {
	normalized, err := normalizeS3Config(cfg)
	if err != nil {
		return nil, err
	}

	client, err := minio.New(normalized.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(normalized.AccessKey, normalized.SecretKey, ""),
		Secure: normalized.UseSSL,
		Region: normalized.Region,
	})
	if err != nil {
		return nil, err
	}

	return NewS3StoreWithClient(normalized, minioClient{
		client: client,
		region: normalized.Region,
	})
}

func NewS3StoreWithClient(cfg S3Config, client s3Client) (*S3Store, error) {
	normalized, err := normalizeS3Config(cfg)
	if err != nil {
		return nil, err
	}
	if client == nil {
		return nil, fmt.Errorf("s3 client is required")
	}

	return &S3Store{
		config: normalized,
		client: client,
	}, nil
}

func (s *S3Store) Put(ctx context.Context, req PutRequest) (StoredObject, error) {
	object := storedObjectFromRequest(req)
	if err := s.ensureBucket(ctx); err != nil {
		return StoredObject{}, err
	}

	if err := s.client.PutObject(ctx, s.config.Bucket, object.ContentRef, bytes.NewReader(req.Content), object.Size, req.ContentType); err != nil {
		return StoredObject{}, err
	}

	object.BlobPath = "s3://" + s.config.Bucket + "/" + object.ContentRef
	return object, nil
}

func (s *S3Store) ensureBucket(ctx context.Context) error {
	s.ensureBucketOne.Do(func() {
		exists, err := s.client.BucketExists(ctx, s.config.Bucket)
		if err != nil {
			s.ensureBucketErr = err
			return
		}
		if exists {
			return
		}
		s.ensureBucketErr = s.client.MakeBucket(ctx, s.config.Bucket)
	})
	return s.ensureBucketErr
}

func normalizeS3Config(cfg S3Config) (S3Config, error) {
	cfg.Endpoint = strings.TrimSpace(cfg.Endpoint)
	cfg.Region = strings.TrimSpace(cfg.Region)
	cfg.Bucket = strings.TrimSpace(cfg.Bucket)
	cfg.AccessKey = strings.TrimSpace(cfg.AccessKey)
	cfg.SecretKey = strings.TrimSpace(cfg.SecretKey)

	switch {
	case cfg.Endpoint == "":
		return S3Config{}, fmt.Errorf("s3 endpoint is required")
	case cfg.Bucket == "":
		return S3Config{}, fmt.Errorf("s3 bucket is required")
	case cfg.AccessKey == "":
		return S3Config{}, fmt.Errorf("s3 access key is required")
	case cfg.SecretKey == "":
		return S3Config{}, fmt.Errorf("s3 secret key is required")
	}

	if cfg.Region == "" {
		cfg.Region = defaultS3Region
	}

	return cfg, nil
}

func (c minioClient) BucketExists(ctx context.Context, bucket string) (bool, error) {
	return c.client.BucketExists(ctx, bucket)
}

func (c minioClient) MakeBucket(ctx context.Context, bucket string) error {
	return c.client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{Region: c.region})
}

func (c minioClient) PutObject(ctx context.Context, bucket, objectName string, body io.Reader, size int64, contentType string) error {
	_, err := c.client.PutObject(ctx, bucket, objectName, body, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}