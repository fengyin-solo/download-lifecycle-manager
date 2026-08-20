package service

import (
	"dloader/internal/model"
	"dloader/internal/store"
	"errors"
)

var ErrCommit = errors.New("commit failed")

type CommitBatchService struct{ db *store.BatchStore }

func NewCommitBatchService(db *store.BatchStore) *CommitBatchService {
	return &CommitBatchService{db: db}
}
func (s *CommitBatchService) Prepare(id string, items []string) {
	s.db.Save(&model.Batch{ID: id, Items: items})
}
func (s *CommitBatchService) Commit(id string, fail bool) error {
	b := s.db.Get(id)
	if b == nil {
		return errors.New("missing")
	}
	if !b.CanCommit() {
		return ErrCommit
	}
	// 提交失败时不应将批次的已提交状态落库，否则后续查询会把它当成成功数据，
	// 清理流程因此误处理。先校验，仅在成功路径上变更并持久化状态。
	if fail {
		return ErrCommit
	}
	b.MarkCommitted()
	s.db.Commit(b)
	return nil
}
func (s *CommitBatchService) Read(id string) *model.Batch { return s.db.Get(id) }
