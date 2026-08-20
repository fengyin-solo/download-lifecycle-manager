package handler

import (
	"dloader/internal/model"
	"dloader/internal/service"
)

type WindowEndpoint struct{ svc *service.WindowService }

func NewWindowEndpoint(s *service.WindowService) *WindowEndpoint { return &WindowEndpoint{svc: s} }
func (h *WindowEndpoint) CloseAndWrite(id string, n int64) error {
	h.svc.Close(id)
	_ = h.svc.Write(id, n)
	return nil
}
func (h *WindowEndpoint) Write(id string, n int64) error { _ = h.svc.Write(id, n); return nil }
func (h *WindowEndpoint) Read(id string) *model.Window   { return h.svc.Read(id) }
