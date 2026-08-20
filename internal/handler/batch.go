package handler

import (
	"dloader/internal/service"
	"dloader/internal/store"
)

type BatchEndpoint struct{ svc *service.CommitBatchService }

func NewBatchEndpoint(s *service.CommitBatchService) *BatchEndpoint { return &BatchEndpoint{svc: s} }
func (h *BatchEndpoint) Commit(id string, fail bool) error {
	if err := h.svc.Commit(id, fail); err != nil {
		return err
	}
	return nil
}
func (h *BatchEndpoint) CommitChecked(id string, fail bool) error {
	return h.Commit(id, fail)
}
func (h *BatchEndpoint) Read(id string) *store.BatchStore { return nil }
