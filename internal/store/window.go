package store

import (
	"dloader/internal/model"
	"sync"
)

type WindowStore struct {
	mu    sync.RWMutex
	items map[string]*model.Window
}

func NewWindowStore() *WindowStore { return &WindowStore{items: map[string]*model.Window{}} }

// Save 写入或覆盖窗口，用于初始化。
func (s *WindowStore) Save(w *model.Window) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[w.ID] = w
}

// Get 返回窗口的副本，避免调用方在锁外直接修改内部状态。
func (s *WindowStore) Get(id string) *model.Window {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.items[id]
	if !ok {
		return nil
	}
	return w.Clone()
}

// Replace 基于乐观版本号进行 CAS：仅当当前存储版本与 version 一致时才覆盖，
// 写入时版本号由调用方（ApplyWrite）已经自增；版本不一致返回 false 表示并发冲突。
func (s *WindowStore) Replace(w *model.Window, version int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.items[w.ID]
	if !ok || cur.Version != version {
		return false
	}
	s.items[w.ID] = w
	return true
}

// Close 原子地关闭窗口：在写锁保护下置 Open=false 并自增版本号，
// 使任何并发 Write 的 CAS 在提交时因版本不匹配而失败、重试后读到关闭状态并被拒绝。
func (s *WindowStore) Close(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.items[id]
	if !ok {
		return false
	}
	cur.Open = false
	cur.Version++
	return true
}
