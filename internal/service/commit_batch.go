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
	s.db.Save(&model.Batch{ID: id, Items: append([]string(nil), items...)})
}
func (s *CommitBatchService) Commit(id string, fail bool) error {
	b := s.db.Get(id)
	if b == nil {
		return errors.New("missing")
	}
	if fail {
		return ErrCommit
	}
	if !b.MarkCommitted() {
		return errors.New("invalid batch state")
	}
	if !s.db.Commit(b) {
		return errors.New("commit conflict")
	}
	return nil
}
func (s *CommitBatchService) Read(id string) *model.Batch { return s.db.Get(id) }
