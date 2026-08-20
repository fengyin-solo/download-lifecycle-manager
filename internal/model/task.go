package model

import (
	"strings"
	"time"
)

// 任务状态常量。
const (
	TaskPending     = "pending"
	TaskDownloading = "downloading"
	TaskPaused      = "paused"
	TaskCompleted   = "completed"
	TaskFailed      = "failed"
)

// taskTransitions 定义任务状态机的合法流转。
var taskTransitions = map[string]map[string]bool{
	TaskPending:     {TaskDownloading: true, TaskFailed: true},
	TaskDownloading: {TaskPaused: true, TaskCompleted: true, TaskFailed: true},
	TaskPaused:      {TaskDownloading: true, TaskFailed: true},
	TaskFailed:      {TaskDownloading: true},
}

// CanTransitionTask 判断任务能否从 from 状态流转到 to 状态。
func CanTransitionTask(from, to string) bool {
	if m, ok := taskTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Task 表示一个下载任务。
type Task struct {
	ID             string    `json:"id"`
	URL            string    `json:"url"`
	FileName       string    `json:"file_name"`
	Status         string    `json:"status"`
	TotalSize      int64     `json:"total_size"`
	DownloadedSize int64     `json:"downloaded_size"`
	ChunkCount     int       `json:"chunk_count"`
	RetryCount     int       `json:"retry_count"`
	MaxRetries     int       `json:"max_retries"`
	LastError      string    `json:"last_error,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Validate 规范化并校验任务字段。
func (t *Task) Validate() error {
	t.URL = strings.TrimSpace(t.URL)
	t.FileName = strings.TrimSpace(t.FileName)
	if t.URL == "" {
		return NewValidationError("url", "下载地址不能为空")
	}
	if !strings.HasPrefix(t.URL, "http://") && !strings.HasPrefix(t.URL, "https://") {
		return NewValidationError("url", "下载地址必须以 http:// 或 https:// 开头")
	}
	if t.FileName == "" {
		return NewValidationError("file_name", "文件名不能为空")
	}
	if t.TotalSize < 0 {
		return NewValidationError("total_size", "总大小不能为负数")
	}
	if t.DownloadedSize < 0 {
		return NewValidationError("downloaded_size", "已下载大小不能为负数")
	}
	if t.DownloadedSize > t.TotalSize && t.TotalSize > 0 {
		return NewValidationError("downloaded_size", "已下载大小不能超过总大小")
	}
	if t.MaxRetries < 0 {
		return NewValidationError("max_retries", "最大重试次数不能为负数")
	}
	if t.Status == "" {
		t.Status = TaskPending
	}
	switch t.Status {
	case TaskPending, TaskDownloading, TaskPaused, TaskCompleted, TaskFailed:
	default:
		return NewValidationError("status", "任务状态不合法")
	}
	return nil
}

// TaskFilter 任务列表筛选条件。
type TaskFilter struct {
	Status  string
	Keyword string
}

// Match 判断任务是否命中筛选条件。
func (f TaskFilter) Match(t *Task) bool {
	if f.Status != "" && t.Status != f.Status {
		return false
	}
	if k := strings.ToLower(strings.TrimSpace(f.Keyword)); k != "" {
		if !strings.Contains(strings.ToLower(t.FileName), k) &&
			!strings.Contains(strings.ToLower(t.URL), k) {
			return false
		}
	}
	return true
}

// Progress 任务进度信息。
type Progress struct {
	TaskID         string  `json:"task_id"`
	Status         string  `json:"status"`
	TotalSize      int64   `json:"total_size"`
	DownloadedSize int64   `json:"downloaded_size"`
	Percent        float64 `json:"percent"`
}
