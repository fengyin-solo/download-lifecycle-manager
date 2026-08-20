package service

import (
	"time"

	"dloader/internal/model"
)

// BatchResult 批量操作结果。
type BatchResult struct {
	Total     int      `json:"total"`
	Succeeded int      `json:"succeeded"`
	Failed    int      `json:"failed"`
	FailedIDs []string `json:"failed_ids,omitempty"`
}

// BatchRetryFailed 批量重试所有失败且未超过最大重试次数的任务。
func (s *Service) BatchRetryFailed() *BatchResult {
	res := &BatchResult{FailedIDs: []string{}}
	for _, t := range s.store.ListTasks() {
		if t.Status != model.TaskFailed {
			continue
		}
		res.Total++
		if t.RetryCount >= t.MaxRetries {
			res.Failed++
			res.FailedIDs = append(res.FailedIDs, t.ID)
			continue
		}
		t.Status = model.TaskDownloading
		t.LastError = ""
		t.UpdatedAt = time.Now()
		if err := s.store.UpdateTask(t); err != nil {
			res.Failed++
			res.FailedIDs = append(res.FailedIDs, t.ID)
			continue
		}
		s.recordHistory(t.ID, model.ActionRetried, "")
		res.Succeeded++
	}
	return res
}

// BatchPauseDownloading 批量暂停所有下载中的任务。
func (s *Service) BatchPauseDownloading() *BatchResult {
	res := &BatchResult{FailedIDs: []string{}}
	for _, t := range s.store.ListTasks() {
		if t.Status != model.TaskDownloading {
			continue
		}
		res.Total++
		t.Status = model.TaskPaused
		t.UpdatedAt = time.Now()
		if err := s.store.UpdateTask(t); err != nil {
			res.Failed++
			res.FailedIDs = append(res.FailedIDs, t.ID)
			continue
		}
		s.recordHistory(t.ID, model.ActionPaused, "")
		res.Succeeded++
	}
	return res
}

// BatchDeleteCompleted 批量删除所有已完成任务，并级联清理关联的分片与历史。
func (s *Service) BatchDeleteCompleted() *BatchResult {
	res := &BatchResult{FailedIDs: []string{}}
	for _, t := range s.store.ListTasks() {
		if t.Status != model.TaskCompleted {
			continue
		}
		res.Total++
		if err := s.deleteTaskCascade(t.ID); err != nil {
			res.Failed++
			res.FailedIDs = append(res.FailedIDs, t.ID)
			continue
		}
		res.Succeeded++
	}
	return res
}

// deleteTaskCascade 删除任务及其关联的分片与历史记录。
func (s *Service) deleteTaskCascade(taskID string) error {
	for _, c := range s.store.ListChunksByTask(taskID) {
		_ = s.store.DeleteChunk(c.ID)
	}
	for _, h := range s.store.ListHistoriesByTask(taskID) {
		_ = s.store.DeleteHistory(h.ID)
	}
	return s.store.DeleteTask(taskID)
}
