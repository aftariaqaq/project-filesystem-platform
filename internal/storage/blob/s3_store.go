package blob

import "context"

type S3Store struct {
	fallback *MemoryStore
}

func NewS3Store() *S3Store {
	return &S3Store{fallback: NewMemoryStore()}
}

func (s *S3Store) Put(ctx context.Context, req PutRequest) (StoredObject, error) {
	return s.fallback.Put(ctx, req)
}
