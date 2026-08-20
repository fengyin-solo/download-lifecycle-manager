// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"dloader/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// Task
	CreateTask(t *model.Task) error
	GetTask(id string) (*model.Task, error)
	GetTaskByURL(url string) (*model.Task, error)
	ListTasks() []*model.Task
	UpdateTask(t *model.Task) error
	DeleteTask(id string) error
	// Chunk
	CreateChunk(c *model.Chunk) error
	GetChunk(id string) (*model.Chunk, error)
	ListChunks() []*model.Chunk
	ListChunksByTask(taskID string) []*model.Chunk
	UpdateChunk(c *model.Chunk) error
	DeleteChunk(id string) error
	// History
	CreateHistory(h *model.History) error
	GetHistory(id string) (*model.History, error)
	ListHistories() []*model.History
	ListHistoriesByTask(taskID string) []*model.History
	DeleteHistory(id string) error
}
