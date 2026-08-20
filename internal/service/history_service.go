package service

import (
	"sort"

	"dloader/internal/model"
)

// GetHistory 查询单条历史记录。
func (s *Service) GetHistory(id string) (*model.History, error) {
	return s.store.GetHistory(id)
}

// ListHistories 分页筛选查询历史记录，按创建时间倒序。
func (s *Service) ListHistories(filter model.HistoryFilter, page, size int) ([]*model.History, int, error) {
	all := s.store.ListHistories()
	matched := make([]*model.History, 0, len(all))
	for _, h := range all {
		if filter.Match(h) {
			matched = append(matched, h)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.History{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}
