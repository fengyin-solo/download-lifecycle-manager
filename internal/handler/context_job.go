package handler
import("context";"dloader/internal/model";"dloader/internal/service")
type ContextJobEndpoint struct{svc *service.ContextJobService}
func NewContextJobEndpoint(s *service.ContextJobService)*ContextJobEndpoint{return &ContextJobEndpoint{svc:s}}
func(h *ContextJobEndpoint)Retry(ctx context.Context,id string)(*model.ContextJob,error){return h.svc.Retry(ctx,id)}

