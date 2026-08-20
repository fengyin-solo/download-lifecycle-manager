package store

import (
	"sync"

	"dloader/internal/model"
)

// MemoryStore 基于内存的 Store 实现。
type MemoryStore struct {
	mu        sync.RWMutex
	tasks     map[string]*model.Task
	chunks    map[string]*model.Chunk
	histories map[string]*model.History
}

// NewMemoryStore 创建一个空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tasks:     make(map[string]*model.Task),
		chunks:    make(map[string]*model.Chunk),
		histories: make(map[string]*model.History),
	}
}

var _ Store = (*MemoryStore)(nil)
