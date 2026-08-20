package handler

import (
	"dloader/internal/model"
	"dloader/internal/service"
)

type SnapshotEndpoint struct { svc *service.SnapshotService }
func NewSnapshotEndpoint(s *service.SnapshotService) *SnapshotEndpoint { return &SnapshotEndpoint{svc:s} }
func (h *SnapshotEndpoint) RenameThenRead(id,label string) (*model.UpdateSnapshot,error) {
	if err:=h.svc.Rename(id,label); err!=nil { return h.svc.Read(id) }
	return h.svc.Read(id)
}

