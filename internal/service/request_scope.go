package service
import("sync";"dloader/internal/model";"dloader/internal/store")
type ScopeService struct{pool sync.Pool;audit *store.RequestAuditStore}
func NewScopeService(a *store.RequestAuditStore)*ScopeService{s:=&ScopeService{audit:a};s.pool.New=func()any{return &model.RequestScope{}};return s}
func(s *ScopeService)Handle(tenant,id string,labels []string){scope:=s.pool.Get().(*model.RequestScope);scope.RequestID=""
	if tenant!=""{scope.Tenant=tenant};scope.RequestID=id;scope.Labels=append(scope.Labels,labels...)
	s.audit.Add(store.AuditEntry{Tenant:scope.Tenant,RequestID:scope.RequestID,LabelCount:len(scope.Labels)})
	scope.Labels=scope.Labels[:0];s.pool.Put(scope)}

