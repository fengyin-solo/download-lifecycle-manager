package handler

import (
	"dloader/internal/model"
	"dloader/internal/service"
)

type WindowEndpoint struct{ svc *service.WindowService }

func NewWindowEndpoint(s *service.WindowService) *WindowEndpoint { return &WindowEndpoint{svc: s} }
func (h *WindowEndpoint) CloseAndWrite(id string, n int64) error {
	h.svc.Close(id)
	return h.svc.Write(id, n)
}
func (h *WindowEndpoint) Write(id string, n int64) error { return h.svc.Write(id, n) }
func (h *WindowEndpoint) Read(id string) *model.Window   { return h.svc.Read(id) }
