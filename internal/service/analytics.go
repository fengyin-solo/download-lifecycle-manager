package service

import "dloader/internal/model"

// DownloadOverview 全局下载概览。
type DownloadOverview struct {
	TaskCount       int     `json:"task_count"`
	ActiveCount     int     `json:"active_count"`
	CompletedCount  int     `json:"completed_count"`
	FailedCount     int     `json:"failed_count"`
	TotalBytes      int64   `json:"total_bytes"`
	DownloadedBytes int64   `json:"downloaded_bytes"`
	CompletedBytes  int64   `json:"completed_bytes"`
	CompletionRate  float64 `json:"completion_rate"`
}

// GetDownloadOverview 统计全局下载概览：任务数、字节量与整体完成率。
func (s *Service) GetDownloadOverview() *DownloadOverview {
	ov := &DownloadOverview{}
	for _, t := range s.store.ListTasks() {
		ov.TaskCount++
		ov.TotalBytes += t.TotalSize
		ov.DownloadedBytes += t.DownloadedSize
		switch t.Status {
		case model.TaskDownloading:
			ov.ActiveCount++
		case model.TaskCompleted:
			ov.CompletedCount++
			ov.CompletedBytes += t.TotalSize
		case model.TaskFailed:
			ov.FailedCount++
		}
	}
	if ov.TotalBytes > 0 {
		ov.CompletionRate = float64(ov.CompletedBytes) / float64(ov.TotalBytes)
	}
	return ov
}

// BandwidthByStatus 各状态任务的总字节分布。
type BandwidthByStatus struct {
	Pending     int64 `json:"pending"`
	Downloading int64 `json:"downloading"`
	Paused      int64 `json:"paused"`
	Completed   int64 `json:"completed"`
	Failed      int64 `json:"failed"`
}

// GetBandwidthByStatus 按任务状态统计总字节量。
func (s *Service) GetBandwidthByStatus() *BandwidthByStatus {
	b := &BandwidthByStatus{}
	for _, t := range s.store.ListTasks() {
		switch t.Status {
		case model.TaskPending:
			b.Pending += t.TotalSize
		case model.TaskDownloading:
			b.Downloading += t.TotalSize
		case model.TaskPaused:
			b.Paused += t.TotalSize
		case model.TaskCompleted:
			b.Completed += t.TotalSize
		case model.TaskFailed:
			b.Failed += t.TotalSize
		}
	}
	return b
}

// TaskChunkSummary 单任务分片进度汇总。
type TaskChunkSummary struct {
	TaskID          string  `json:"task_id"`
	ChunkCount      int     `json:"chunk_count"`
	CompletedChunks int     `json:"completed_chunks"`
	FailedChunks    int     `json:"failed_chunks"`
	ChunkPercent    float64 `json:"chunk_percent"`
}

// GetTaskChunkSummary 统计单个任务的分片完成情况。
func (s *Service) GetTaskChunkSummary(taskID string) (*TaskChunkSummary, error) {
	if _, err := s.store.GetTask(taskID); err != nil {
		return nil, err
	}
	sum := &TaskChunkSummary{TaskID: taskID}
	for _, c := range s.store.ListChunksByTask(taskID) {
		sum.ChunkCount++
		switch c.Status {
		case model.ChunkCompleted:
			sum.CompletedChunks++
		case model.ChunkFailed:
			sum.FailedChunks++
		}
	}
	if sum.ChunkCount > 0 {
		sum.ChunkPercent = float64(sum.CompletedChunks) / float64(sum.ChunkCount) * 100
	}
	return sum, nil
}

// HistoryStats 操作历史动作分布统计。
type HistoryStats struct {
	Total    int            `json:"total"`
	ByAction map[string]int `json:"by_action"`
}

// GetHistoryStats 统计全部操作历史的动作分布。
func (s *Service) GetHistoryStats() *HistoryStats {
	hs := &HistoryStats{ByAction: make(map[string]int)}
	for _, h := range s.store.ListHistories() {
		hs.Total++
		hs.ByAction[h.Action]++
	}
	return hs
}

// RetryStats 失败任务重试情况统计。
type RetryStats struct {
	FailedCount    int `json:"failed_count"`
	ExhaustedCount int `json:"exhausted_count"`
	RetryableCount int `json:"retryable_count"`
}

// GetRetryStats 统计失败任务中可重试与重试次数已用尽的数量。
func (s *Service) GetRetryStats() *RetryStats {
	rs := &RetryStats{}
	for _, t := range s.store.ListTasks() {
		if t.Status != model.TaskFailed {
			continue
		}
		rs.FailedCount++
		if t.RetryCount >= t.MaxRetries {
			rs.ExhaustedCount++
		} else {
			rs.RetryableCount++
		}
	}
	return rs
}
