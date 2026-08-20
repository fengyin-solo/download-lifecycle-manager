package store

import (
	"sync"

	"dloader/internal/model"
)

type DispatchStore struct {
	mu    sync.Mutex
	items map[string]*model.Dispatch
}

func NewDispatchStore() *DispatchStore { return &DispatchStore{items: map[string]*model.Dispatch{}} }

func (s *DispatchStore) Save(d *model.Dispatch) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[d.ID] = d
}

// Get 返回派发记录的快照副本，调用方对其修改不会影响存储中的对象。
func (s *DispatchStore) Get(id string) *model.Dispatch {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.items[id]
	if !ok {
		return nil
	}
	return d.Clone()
}

// Mutate 在持锁期间原子地加载、修改并写回派发记录。
// 所有读-校验-写的操作（如取消、投递）必须经由它执行，以避免
// 先读后写窗口内被其它操作（例如取消）插入导致的状态错乱。
// 返回更新后的记录；若 id 不存在则返回 nil, false。
func (s *DispatchStore) Mutate(id string, fn func(d *model.Dispatch)) (*model.Dispatch, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.items[id]
	if !ok {
		return nil, false
	}
	fn(d)
	s.items[id] = d
	return d, true
}
