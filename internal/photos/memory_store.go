package photos

import (
	"context"
	"sort"
	"sync"
)

// MemoryStore keeps photos in a map; used for tests and local dev.
type MemoryStore struct {
	mu     sync.RWMutex
	photos map[string]Photo
}

var _ Store = (*MemoryStore)(nil) // compile-time check

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{photos: make(map[string]Photo)}
}

func (s *MemoryStore) List(_ context.Context, theme string) ([]Photo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []Photo{}
	for _, p := range s.photos {
		if theme == "" || p.Theme == theme {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *MemoryStore) Get(_ context.Context, id string) (Photo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.photos[id]
	if !ok {
		return Photo{}, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) Create(_ context.Context, p Photo) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.photos[p.ID]; ok {
		return ErrAlreadyExists
	}
	s.photos[p.ID] = p
	return nil
}

func (s *MemoryStore) Update(_ context.Context, p Photo) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.photos[p.ID]; !ok {
		return ErrNotFound
	}
	s.photos[p.ID] = p
	return nil
}

func (s *MemoryStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.photos[id]; !ok {
		return ErrNotFound
	}
	delete(s.photos, id)
	return nil
}
