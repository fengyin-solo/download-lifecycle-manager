package handler
import("dloader/internal/service";"dloader/internal/store")
type ScopeEndpoint struct{svc *service.ScopeService;audit *store.RequestAuditStore}
func NewScopeEndpoint(s *service.ScopeService,a *store.RequestAuditStore)*ScopeEndpoint{return &ScopeEndpoint{svc:s,audit:a}}
func(h *ScopeEndpoint)Post(tenant,id string,labels []string)store.AuditEntry{h.svc.Handle(tenant,id,labels);return h.audit.Last()}

