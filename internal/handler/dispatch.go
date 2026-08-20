package handler

import "dloader/internal/service"

type DispatchEndpoint struct{ svc *service.DispatchService }

func NewDispatchEndpoint(s *service.DispatchService) *DispatchEndpoint {
	return &DispatchEndpoint{svc: s}
}
func (h *DispatchEndpoint) CancelThenDeliver(id string, gen int) error {
	h.svc.Cancel(id)
	if err := h.svc.Deliver(id, gen); err != nil {
		return err
	}
	return nil
}
func (h *DispatchEndpoint) Deliver(id string, gen int) error {
	if err := h.svc.Deliver(id, gen); err != nil {
		return err
	}
	return nil
}
func (h *DispatchEndpoint) State(id string) (string, int) {
	d := h.svc.Read(id)
	return d.State, d.Events
}
