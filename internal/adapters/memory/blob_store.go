package memory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"feedbacko/internal/application"
	"feedbacko/internal/domain"
)

var _ application.BlobStore = (*BlobStore)(nil)

// BlobStore is intentionally used only by tests.
type BlobStore struct {
	mu    sync.RWMutex
	items map[string]application.Blob
}

func NewBlobStore() *BlobStore { return &BlobStore{items: map[string]application.Blob{}} }

func (s *BlobStore) Put(_ context.Context, key, contentType string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[key] = application.Blob{Data: append([]byte(nil), data...), ContentType: contentType}
	return nil
}

func (s *BlobStore) PresignPut(_ context.Context, key, _ string, _ time.Duration) (string, error) {
	return "https://uploads.test/" + key, nil
}

func (s *BlobStore) PresignGet(_ context.Context, key string, _ time.Duration) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.items[key]; !ok {
		return "", domain.ErrNotFound
	}
	return "https://media.test/" + key, nil
}

func (s *BlobStore) Stat(_ context.Context, key string) (application.BlobInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[key]
	if !ok {
		return application.BlobInfo{}, domain.ErrNotFound
	}
	return application.BlobInfo{Size: int64(len(item.Data)), ContentType: item.ContentType}, nil
}

func (s *BlobStore) Promote(_ context.Context, temporaryKey, finalKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[temporaryKey]
	if !ok {
		return fmt.Errorf("finalizar mídia: %w", domain.ErrNotFound)
	}
	s.items[finalKey] = item
	delete(s.items, temporaryKey)
	return nil
}

func (s *BlobStore) Get(_ context.Context, key string) (application.Blob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[key]
	if !ok {
		return application.Blob{}, domain.ErrNotFound
	}
	item.Data = append([]byte(nil), item.Data...)
	return item, nil
}

func (s *BlobStore) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, key)
	return nil
}
