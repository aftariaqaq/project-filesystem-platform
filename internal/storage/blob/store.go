package blob

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
)

type Store interface {
	Put(ctx context.Context, req PutRequest) (StoredObject, error)
}

type PutRequest struct {
	Content     []byte
	ContentType string
}

type StoredObject struct {
	ContentRef  string `json:"content_ref"`
	Checksum    string `json:"checksum"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
	BlobPath    string `json:"blob_path"`
}

type MemoryStore struct {
	mu      sync.Mutex
	objects map[string][]byte
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{objects: map[string][]byte{}}
}

func (s *MemoryStore) Put(_ context.Context, req PutRequest) (StoredObject, error) {
	object := storedObjectFromRequest(req)
	object.BlobPath = "memory://" + object.ContentRef

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.objects[object.ContentRef]; !ok {
		s.objects[object.ContentRef] = append([]byte(nil), req.Content...)
	}

	return object, nil
}

func storedObjectFromRequest(req PutRequest) StoredObject {
	sum := sha256.Sum256(req.Content)
	checksum := "sha256:" + hex.EncodeToString(sum[:])
	contentRef := fmt.Sprintf("obj-%s", hex.EncodeToString(sum[:8]))

	return StoredObject{
		ContentRef:  contentRef,
		Checksum:    checksum,
		Size:        int64(len(req.Content)),
		ContentType: req.ContentType,
	}
}