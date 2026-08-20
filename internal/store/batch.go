package store

import (
	"dloader/internal/model"
	"sync"
)

type BatchStore struct {
	mu    sync.Mutex
	items map[string]*model.Batch
}

func NewBatchStore() *BatchStore { return &BatchStore{items: map[string]*model.Batch{}} }
func (s *BatchStore) Save(b *model.Batch) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[b.ID] = b.Clone()
}
func (s *BatchStore) Get(id string) *model.Batch {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.items[id]
	return b.Clone()
}
func (s *BatchStore) Commit(b *model.Batch) bool {
	if b == nil || !b.Committed {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current := s.items[b.ID]
	if current == nil || current.Committed {
		return false
	}
	s.items[b.ID] = b.Clone()
	return true
}
