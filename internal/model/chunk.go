package model

import (
	"strings"
	"time"
)

// 分片状态常量。
const (
	ChunkPending     = "pending"
	ChunkDownloading = "downloading"
	ChunkCompleted   = "completed"
	ChunkFailed      = "failed"
)

// Chunk 表示下载任务的一个分片。
type Chunk struct {
	ID          string    `json:"id"`
	TaskID      string    `json:"task_id"`
	Index       int       `json:"index"`
	Offset      int64     `json:"offset"`
	Size        int64     `json:"size"`
	Downloaded  int64     `json:"downloaded"`
	Status      string    `json:"status"`
	Checksum    string    `json:"checksum,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 规范化并校验分片字段。
func (c *Chunk) Validate() error {
	c.TaskID = strings.TrimSpace(c.TaskID)
	c.Checksum = strings.TrimSpace(c.Checksum)
	if c.TaskID == "" {
		return NewValidationError("task_id", "任务 ID 不能为空")
	}
	if c.Index < 0 {
		return NewValidationError("index", "分片序号不能为负数")
	}
	if c.Offset < 0 {
		return NewValidationError("offset", "分片偏移不能为负数")
	}
	if c.Size <= 0 {
		return NewValidationError("size", "分片大小必须大于 0")
	}
	if c.Downloaded < 0 {
		return NewValidationError("downloaded", "已下载大小不能为负数")
	}
	if c.Downloaded > c.Size {
		return NewValidationError("downloaded", "已下载大小不能超过分片大小")
	}
	if c.Status == "" {
		c.Status = ChunkPending
	}
	switch c.Status {
	case ChunkPending, ChunkDownloading, ChunkCompleted, ChunkFailed:
	default:
		return NewValidationError("status", "分片状态不合法")
	}
	return nil
}

// ChunkFilter 分片列表筛选条件。
type ChunkFilter struct {
	TaskID string
	Status string
}

// Match 判断分片是否命中筛选条件。
func (f ChunkFilter) Match(c *Chunk) bool {
	if f.TaskID != "" && c.TaskID != f.TaskID {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	return true
}
