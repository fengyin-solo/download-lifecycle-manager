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
	b.MarkCommitted()
	s.db.Commit(b)
	if fail {
		return ErrCommit
	}
	return nil
}
func (s *CommitBatchService) Read(id string) *model.Batch { return s.db.Get(id) }
