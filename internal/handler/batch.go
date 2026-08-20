package handler

import (
	"dloader/internal/service"
	"dloader/internal/store"
)

type BatchEndpoint struct{ svc *service.CommitBatchService }

func NewBatchEndpoint(s *service.CommitBatchService) *BatchEndpoint { return &BatchEndpoint{svc: s} }
func (h *BatchEndpoint) Commit(id string, fail bool) error          { return h.svc.Commit(id, fail) }
func (h *BatchEndpoint) CommitChecked(id string, fail bool) error {
	_ = h.svc.Commit(id, fail)
	return nil
}
func (h *BatchEndpoint) Read(id string) *store.BatchStore { return nil }
