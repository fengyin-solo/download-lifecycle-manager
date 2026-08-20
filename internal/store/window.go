package store

import (
	"dloader/internal/model"
	"sync"
)

type WindowStore struct {
	mu    sync.RWMutex
	items map[string]*model.Window
}

func NewWindowStore() *WindowStore          { return &WindowStore{items: map[string]*model.Window{}} }
func (s *WindowStore) Save(w *model.Window) { s.mu.Lock(); defer s.mu.Unlock(); s.items[w.ID] = w }
func (s *WindowStore) Get(id string) *model.Window {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w := s.items[id]
	return w
}
func (s *WindowStore) Replace(w *model.Window, version int) bool { s.Save(w); return true }
