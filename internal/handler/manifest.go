package handler
import"dloader/internal/service"
type ManifestEndpoint struct{svc *service.ManifestService}
func NewManifestEndpoint(s *service.ManifestService)*ManifestEndpoint{return &ManifestEndpoint{svc:s}}
func(h *ManifestEndpoint)Upload(id,raw string){h.svc.Upload(id,raw)}
func(h *ManifestEndpoint)Export(id string)[]string{return h.svc.Export(id)}

