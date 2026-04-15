package blob

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestNewStoreDefaultsToMemoryBlobPaths(t *testing.T) {
	store, err := NewStore(Config{})
	if err != nil {
		t.Fatalf("NewStore returned error: %v", err)
	}

	obj, err := store.Put(context.Background(), PutRequest{
		Content:     []byte("hello"),
		ContentType: "text/plain",
	})
	if err != nil {
		t.Fatalf("Put returned error: %v", err)
	}

	if !strings.HasPrefix(obj.BlobPath, "memory://") {
		t.Fatalf("expected memory blob path, got %q", obj.BlobPath)
	}
	if obj.BlobPath != "memory://"+obj.ContentRef {
		t.Fatalf("expected blob path to include content ref, got %q", obj.BlobPath)
	}
}

func TestNewStoreRequiresS3Settings(t *testing.T) {
	_, err := NewStore(Config{
		Driver: "s3",
	})
	if err == nil {
		t.Fatal("expected error for incomplete s3 config")
	}
	if !strings.Contains(err.Error(), "endpoint") {
		t.Fatalf("expected missing endpoint error, got %v", err)
	}
}

func TestS3StorePutUploadsToBucketAndReturnsS3BlobPath(t *testing.T) {
	client := &fakeS3Client{}
	store, err := NewS3StoreWithClient(S3Config{
		Endpoint:  "127.0.0.1:9000",
		Region:    "us-east-1",
		Bucket:    "platform-content",
		AccessKey: "minioadmin",
		SecretKey: "minioadmin",
	}, client)
	if err != nil {
		t.Fatalf("NewS3StoreWithClient returned error: %v", err)
	}

	obj, err := store.Put(context.Background(), PutRequest{
		Content:     []byte("hello"),
		ContentType: "text/plain",
	})
	if err != nil {
		t.Fatalf("Put returned error: %v", err)
	}

	if !client.bucketCreated {
		t.Fatal("expected bucket to be created when missing")
	}
	if client.putBucket != "platform-content" {
		t.Fatalf("expected bucket platform-content, got %q", client.putBucket)
	}
	if client.putContentType != "text/plain" {
		t.Fatalf("expected content type text/plain, got %q", client.putContentType)
	}
	if got := string(client.putBody); got != "hello" {
		t.Fatalf("expected uploaded body hello, got %q", got)
	}
	if obj.BlobPath != "s3://platform-content/"+obj.ContentRef {
		t.Fatalf("unexpected blob path %q", obj.BlobPath)
	}
}

type fakeS3Client struct {
	bucketExists   bool
	bucketCreated  bool
	putBucket      string
	putObjectName  string
	putContentType string
	putBody        []byte
}

func (f *fakeS3Client) BucketExists(context.Context, string) (bool, error) {
	return f.bucketExists, nil
}

func (f *fakeS3Client) MakeBucket(_ context.Context, bucket string) error {
	f.bucketCreated = true
	f.bucketExists = true
	f.putBucket = bucket
	return nil
}

func (f *fakeS3Client) PutObject(_ context.Context, bucket, objectName string, body io.Reader, size int64, contentType string) error {
	f.putBucket = bucket
	f.putObjectName = objectName
	f.putContentType = contentType
	raw, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if int64(len(raw)) != size {
		return errors.New("size mismatch")
	}
	f.putBody = bytes.Clone(raw)
	return nil
}