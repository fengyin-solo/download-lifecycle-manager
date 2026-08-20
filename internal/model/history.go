package model

import (
	"strings"
	"time"
)

// 历史动作常量。
const (
	ActionCreated   = "created"
	ActionStarted   = "started"
	ActionPaused    = "paused"
	ActionResumed   = "resumed"
	ActionCompleted = "completed"
	ActionFailed    = "failed"
	ActionRetried   = "retried"
)

// History 表示任务的操作历史记录。
type History struct {
	ID        string    `json:"id"`
	TaskID    string    `json:"task_id"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Validate 规范化并校验历史记录字段。
func (h *History) Validate() error {
	h.TaskID = strings.TrimSpace(h.TaskID)
	h.Action = strings.TrimSpace(h.Action)
	h.Detail = strings.TrimSpace(h.Detail)
	if h.TaskID == "" {
		return NewValidationError("task_id", "任务 ID 不能为空")
	}
	if h.Action == "" {
		return NewValidationError("action", "动作不能为空")
	}
	switch h.Action {
	case ActionCreated, ActionStarted, ActionPaused, ActionResumed, ActionCompleted, ActionFailed, ActionRetried:
	default:
		return NewValidationError("action", "动作不合法")
	}
	return nil
}

// HistoryFilter 历史记录筛选条件。
type HistoryFilter struct {
	TaskID string
	Action string
}

// Match 判断历史记录是否命中筛选条件。
func (f HistoryFilter) Match(h *History) bool {
	if f.TaskID != "" && h.TaskID != f.TaskID {
		return false
	}
	if f.Action != "" && h.Action != f.Action {
		return false
	}
	return true
}
