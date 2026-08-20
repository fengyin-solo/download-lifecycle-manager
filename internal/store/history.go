package store

import "dloader/internal/model"

func (s *MemoryStore) CreateHistory(h *model.History) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.histories[h.ID] = h
	return nil
}

func (s *MemoryStore) GetHistory(id string) (*model.History, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.histories[id]
	if !ok {
		return nil, ErrNotFound
	}
	return h, nil
}

func (s *MemoryStore) ListHistories() []*model.History {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.History, 0, len(s.histories))
	for _, h := range s.histories {
		list = append(list, h)
	}
	return list
}

func (s *MemoryStore) ListHistoriesByTask(taskID string) []*model.History {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.History, 0)
	for _, h := range s.histories {
		if h.TaskID == taskID {
			list = append(list, h)
		}
	}
	return list
}

func (s *MemoryStore) DeleteHistory(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.histories[id]; !ok {
		return ErrNotFound
	}
	delete(s.histories, id)
	return nil
}
