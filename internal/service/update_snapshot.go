package service

import (
	"errors"
	"dloader/internal/model"
	"dloader/internal/store"
)

var ErrEmptyLabel = errors.New("label is empty")

type SnapshotService struct { db *store.SnapshotStore }
func NewSnapshotService(db *store.SnapshotStore) *SnapshotService { return &SnapshotService{db: db} }

func (s *SnapshotService) Create(id, label string) { s.db.Save(&model.UpdateSnapshot{ID:id, Label:label, Revision:1}) }

func (s *SnapshotService) Rename(id, label string) error {
	v, err := s.db.Get(id); if err != nil { return err }
	next := v.Clone()
	next.Label = label
	next.Revision++
	if next.Label == "" { return ErrEmptyLabel }
	s.db.Save(next)
	return nil
}
func (s *SnapshotService) Read(id string) (*model.UpdateSnapshot,error) { return s.db.Get(id) }

