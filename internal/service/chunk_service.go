package service

import (
	"sort"
	"time"

	"dloader/internal/model"
	"dloader/pkg/idgen"
)

// CreateChunk 为任务创建一个分片，校验任务存在且分片序号不冲突。
func (s *Service) CreateChunk(taskID string, index int, offset, size int64) (*model.Chunk, error) {
	if _, err := s.store.GetTask(taskID); err != nil {
		return nil, err
	}
	c := &model.Chunk{
		TaskID: taskID,
		Index:  index,
		Offset: offset,
		Size:   size,
		Status: model.ChunkPending,
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	c.ID = idgen.Hex()
	now := time.Now()
	c.CreatedAt = now
	c.UpdatedAt = now
	if err := s.store.CreateChunk(c); err != nil {
		return nil, err
	}
	return c, nil
}

// GetChunk 查询单个分片。
func (s *Service) GetChunk(id string) (*model.Chunk, error) {
	return s.store.GetChunk(id)
}

// ListChunks 分页筛选查询分片列表，按分片序号升序。
func (s *Service) ListChunks(filter model.ChunkFilter, page, size int) ([]*model.Chunk, int, error) {
	all := s.store.ListChunks()
	matched := make([]*model.Chunk, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].TaskID == matched[j].TaskID {
			return matched[i].Index < matched[j].Index
		}
		return matched[i].TaskID < matched[j].TaskID
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Chunk{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateChunk 更新分片下载进度，并重新聚合任务的整体进度。
func (s *Service) UpdateChunk(id string, downloaded int64, status string) (*model.Chunk, error) {
	c, err := s.store.GetChunk(id)
	if err != nil {
		return nil, err
	}
	if status != "" {
		c.Status = status
	}
	c.Downloaded = downloaded
	if err := c.Validate(); err != nil {
		return nil, err
	}
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateChunk(c); err != nil {
		return nil, err
	}
	s.recalcTaskProgress(c.TaskID)
	return c, nil
}

// DeleteChunk 删除分片。
func (s *Service) DeleteChunk(id string) error {
	return s.store.DeleteChunk(id)
}

// recalcTaskProgress 汇总任务下所有分片的已下载字节数写回任务。
func (s *Service) recalcTaskProgress(taskID string) {
	chunks := s.store.ListChunksByTask(taskID)
	var downloaded int64
	for _, c := range chunks {
		downloaded += c.Downloaded
	}
	t, err := s.store.GetTask(taskID)
	if err != nil {
		return
	}
	t.DownloadedSize = downloaded
	t.UpdatedAt = time.Now()
	if err := s.store.UpdateTask(t); err != nil {
		s.log.Errorf("更新任务进度失败: %v", err)
	}
}
