package service

import "dloader/internal/model"

// TaskStats 任务状态统计结果。
type TaskStats struct {
	Total       int `json:"total"`
	Pending     int `json:"pending"`
	Downloading int `json:"downloading"`
	Paused      int `json:"paused"`
	Completed   int `json:"completed"`
	Failed      int `json:"failed"`
}

// TaskStats 统计各状态任务数量。
func (s *Service) TaskStats() (*TaskStats, error) {
	stats := &TaskStats{}
	for _, t := range s.store.ListTasks() {
		stats.Total++
		switch t.Status {
		case model.TaskPending:
			stats.Pending++
		case model.TaskDownloading:
			stats.Downloading++
		case model.TaskPaused:
			stats.Paused++
		case model.TaskCompleted:
			stats.Completed++
		case model.TaskFailed:
			stats.Failed++
		}
	}
	return stats, nil
}

// ChunkStats 分片状态统计结果。
type ChunkStats struct {
	Total       int `json:"total"`
	Pending     int `json:"pending"`
	Downloading int `json:"downloading"`
	Completed   int `json:"completed"`
	Failed      int `json:"failed"`
}

// ChunkStats 统计各状态分片数量。
func (s *Service) ChunkStats() (*ChunkStats, error) {
	stats := &ChunkStats{}
	for _, c := range s.store.ListChunks() {
		stats.Total++
		switch c.Status {
		case model.ChunkPending:
			stats.Pending++
		case model.ChunkDownloading:
			stats.Downloading++
		case model.ChunkCompleted:
			stats.Completed++
		case model.ChunkFailed:
			stats.Failed++
		}
	}
	return stats, nil
}
