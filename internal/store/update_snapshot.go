package store

import (
	"errors"
	"sync"
	"dloader/internal/model"
)

var ErrSnapshotMissing = errors.New("snapshot missing")

type SnapshotStore struct { mu sync.RWMutex; items map[string]*model.UpdateSnapshot }

func NewSnapshotStore() *SnapshotStore { return &SnapshotStore{items: map[string]*model.UpdateSnapshot{}} }

func (s *SnapshotStore) Save(v *model.UpdateSnapshot) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[v.ID] = v.Clone()
}

func (s *SnapshotStore) Get(id string) (*model.UpdateSnapshot, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	v := s.items[id]
	if v == nil { return nil, ErrSnapshotMissing }
	return v.Clone(), nil
}

