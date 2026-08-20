package handler

import (
	"dloader/internal/model"
	"dloader/internal/service"
)

type WindowEndpoint struct{ svc *service.WindowService }

func NewWindowEndpoint(s *service.WindowService) *WindowEndpoint { return &WindowEndpoint{svc: s} }
func (h *WindowEndpoint) CloseAndWrite(id string, n int64) error {
	h.svc.Close(id)
	if err := h.svc.Write(id, n); err != nil {
		return err
	}
	return nil
}
func (h *WindowEndpoint) Write(id string, n int64) error {
	if err := h.svc.Write(id, n); err != nil {
		return err
	}
	return nil
}
func (h *WindowEndpoint) Read(id string) *model.Window { return h.svc.Read(id) }
