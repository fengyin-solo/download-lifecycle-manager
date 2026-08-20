package handler
import("dloader/internal/model";"dloader/internal/service")
type LeaseEndpoint struct{svc *service.LeaseService}
func NewLeaseEndpoint(s *service.LeaseService)*LeaseEndpoint{return &LeaseEndpoint{svc:s}}
func(h *LeaseEndpoint)Acquire(id,owner string)*model.Lease{return h.svc.Acquire(id,owner)}
func(h *LeaseEndpoint)Release(id,owner string)error{return h.svc.Release(id,owner)}
func(h *LeaseEndpoint)Read(id string)*model.Lease{return h.svc.Read(id)}

