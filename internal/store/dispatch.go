package store

import (
	"dloader/internal/model"
	"sync"
)

type DispatchStore struct {
	mu    sync.Mutex
	items map[string]*model.Dispatch
}

func NewDispatchStore() *DispatchStore          { return &DispatchStore{items: map[string]*model.Dispatch{}} }
func (s *DispatchStore) Save(d *model.Dispatch) { s.mu.Lock(); defer s.mu.Unlock(); s.items[d.ID] = d }
func (s *DispatchStore) Get(id string) *model.Dispatch {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.items[id]
	return d
}
func (s *DispatchStore) Replace(d *model.Dispatch, gen int) bool { s.Save(d); return true }
