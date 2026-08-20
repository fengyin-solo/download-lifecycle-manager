package store

import "dloader/internal/model"

func (s *MemoryStore) CreateTask(t *model.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.tasks {
		if exist.URL == t.URL {
			return ErrConflict
		}
	}
	s.tasks[t.ID] = t
	return nil
}

func (s *MemoryStore) GetTask(id string) (*model.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

func (s *MemoryStore) GetTaskByURL(url string) (*model.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.tasks {
		if t.URL == url {
			return t, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListTasks() []*model.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		list = append(list, t)
	}
	return list
}

func (s *MemoryStore) UpdateTask(t *model.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[t.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.tasks {
		if exist.ID != t.ID && exist.URL == t.URL {
			return ErrConflict
		}
	}
	s.tasks[t.ID] = t
	return nil
}

func (s *MemoryStore) DeleteTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.tasks, id)
	return nil
}
