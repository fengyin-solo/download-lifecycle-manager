package store

import "dloader/internal/model"

func (s *MemoryStore) CreateChunk(c *model.Chunk) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.chunks {
		if exist.TaskID == c.TaskID && exist.Index == c.Index {
			return ErrConflict
		}
	}
	s.chunks[c.ID] = c
	return nil
}

func (s *MemoryStore) GetChunk(id string) (*model.Chunk, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.chunks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListChunks() []*model.Chunk {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Chunk, 0, len(s.chunks))
	for _, c := range s.chunks {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) ListChunksByTask(taskID string) []*model.Chunk {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Chunk, 0)
	for _, c := range s.chunks {
		if c.TaskID == taskID {
			list = append(list, c)
		}
	}
	return list
}

func (s *MemoryStore) UpdateChunk(c *model.Chunk) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.chunks[c.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.chunks {
		if exist.ID != c.ID && exist.TaskID == c.TaskID && exist.Index == c.Index {
			return ErrConflict
		}
	}
	s.chunks[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteChunk(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.chunks[id]; !ok {
		return ErrNotFound
	}
	delete(s.chunks, id)
	return nil
}
