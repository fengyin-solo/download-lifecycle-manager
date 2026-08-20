package service

import (
	"sort"
	"time"

	"dloader/internal/model"
	"dloader/pkg/idgen"
)

// CreateTask 创建下载任务，初始状态为 pending，并记录历史。
func (s *Service) CreateTask(url, fileName string, totalSize int64, maxRetries int) (*model.Task, error) {
	t := &model.Task{
		URL:        url,
		FileName:   fileName,
		TotalSize:  totalSize,
		MaxRetries: maxRetries,
		Status:     model.TaskPending,
	}
	if err := t.Validate(); err != nil {
		return nil, err
	}
	t.ID = idgen.Hex()
	now := time.Now()
	t.CreatedAt = now
	t.UpdatedAt = now
	if err := s.store.CreateTask(t); err != nil {
		return nil, err
	}
	s.recordHistory(t.ID, model.ActionCreated, "")
	return t, nil
}

// GetTask 查询单个任务。
func (s *Service) GetTask(id string) (*model.Task, error) {
	return s.store.GetTask(id)
}

// ListTasks 分页筛选查询任务列表。
func (s *Service) ListTasks(filter model.TaskFilter, page, size int) ([]*model.Task, int, error) {
	all := s.store.ListTasks()
	matched := make([]*model.Task, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Task{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateTask 更新任务的可编辑字段（文件名、最大重试次数）。
func (s *Service) UpdateTask(id, fileName string, maxRetries *int) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if fileName != "" {
		t.FileName = fileName
	}
	if maxRetries != nil {
		t.MaxRetries = *maxRetries
	}
	if err := t.Validate(); err != nil {
		return nil, err
	}
	t.UpdatedAt = time.Now()
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

// DeleteTask 删除任务。
func (s *Service) DeleteTask(id string) error {
	return s.store.DeleteTask(id)
}

// StartTask 启动任务：进入 downloading 状态，必要时按分片大小拆片。
func (s *Service) StartTask(id string) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionTask(t.Status, model.TaskDownloading) {
		return nil, model.NewValidationError("status", "任务当前状态不允许启动")
	}
	if t.ChunkCount == 0 && t.TotalSize > 0 {
		if err := s.splitChunks(t); err != nil {
			return nil, err
		}
	}
	t.Status = model.TaskDownloading
	t.UpdatedAt = time.Now()
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	s.recordHistory(id, model.ActionStarted, "")
	return t, nil
}

// PauseTask 暂停任务。
func (s *Service) PauseTask(id string) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionTask(t.Status, model.TaskPaused) {
		return nil, model.NewValidationError("status", "任务当前状态不允许暂停")
	}
	t.Status = model.TaskPaused
	t.UpdatedAt = time.Now()
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	s.recordHistory(id, model.ActionPaused, "")
	return t, nil
}

// CompleteTask 完成任务。
func (s *Service) CompleteTask(id string) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionTask(t.Status, model.TaskCompleted) {
		return nil, model.NewValidationError("status", "任务当前状态不允许完成")
	}
	t.Status = model.TaskCompleted
	if t.TotalSize > 0 {
		t.DownloadedSize = t.TotalSize
	}
	t.UpdatedAt = time.Now()
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	s.recordHistory(id, model.ActionCompleted, "")
	return t, nil
}

// FailTask 标记任务失败，累计重试次数并记录失败原因。
func (s *Service) FailTask(id, reason string) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionTask(t.Status, model.TaskFailed) {
		return nil, model.NewValidationError("status", "任务当前状态不允许失败")
	}
	t.Status = model.TaskFailed
	t.RetryCount++
	t.LastError = reason
	t.UpdatedAt = time.Now()
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	s.recordHistory(id, model.ActionFailed, reason)
	return t, nil
}

// RetryTask 重试失败任务（需未超过最大重试次数）。
func (s *Service) RetryTask(id string) (*model.Task, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	if t.Status != model.TaskFailed {
		return nil, model.NewValidationError("status", "只有失败状态的任务才能重试")
	}
	if t.RetryCount >= t.MaxRetries {
		return nil, model.NewValidationError("retry_count", "已超过最大重试次数")
	}
	t.Status = model.TaskDownloading
	t.LastError = ""
	t.UpdatedAt = time.Now()
	if err := s.store.UpdateTask(t); err != nil {
		return nil, err
	}
	s.recordHistory(id, model.ActionRetried, "")
	return t, nil
}

// TaskProgress 返回任务进度信息。
func (s *Service) TaskProgress(id string) (*model.Progress, error) {
	t, err := s.store.GetTask(id)
	if err != nil {
		return nil, err
	}
	p := &model.Progress{
		TaskID:         t.ID,
		Status:         t.Status,
		TotalSize:      t.TotalSize,
		DownloadedSize: t.DownloadedSize,
	}
	if t.TotalSize > 0 {
		p.Percent = float64(t.DownloadedSize) / float64(t.TotalSize) * 100
	}
	return p, nil
}

// splitChunks 按默认分片大小将任务拆为多个分片。
func (s *Service) splitChunks(t *model.Task) error {
	chunkSize := s.cfg.DefaultChunkSize
	if chunkSize <= 0 {
		chunkSize = 1 << 20
	}
	n := int((t.TotalSize + chunkSize - 1) / chunkSize)
	now := time.Now()
	for i := 0; i < n; i++ {
		offset := int64(i) * chunkSize
		size := chunkSize
		if offset+size > t.TotalSize {
			size = t.TotalSize - offset
		}
		c := &model.Chunk{
			ID:        idgen.Hex(),
			TaskID:    t.ID,
			Index:     i,
			Offset:    offset,
			Size:      size,
			Status:    model.ChunkPending,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := s.store.CreateChunk(c); err != nil {
			return err
		}
	}
	t.ChunkCount = n
	return nil
}

// recordHistory 记录任务操作历史，失败仅记日志不阻断主流程。
func (s *Service) recordHistory(taskID, action, detail string) {
	h := &model.History{
		ID:        idgen.Hex(),
		TaskID:    taskID,
		Action:    action,
		Detail:    detail,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateHistory(h); err != nil {
		s.log.Errorf("记录历史失败: %v", err)
	}
}
