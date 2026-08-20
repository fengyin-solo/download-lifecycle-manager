package service

import (
	"dloader/internal/model"
	"dloader/internal/store"
	"errors"
)

var ErrLateDelivery = errors.New("late delivery")

type DispatchService struct{ db *store.DispatchStore }

func NewDispatchService(db *store.DispatchStore) *DispatchService { return &DispatchService{db: db} }
func (s *DispatchService) Start(id string) int {
	d := &model.Dispatch{ID: id, State: "running", Generation: 1, Events: 1}
	s.db.Save(d)
	return d.Generation
}
func (s *DispatchService) Cancel(id string) {
	d := s.db.Get(id)
	if d == nil {
		return
	}
	d.Cancel()
	s.db.Save(d)
}
func (s *DispatchService) Deliver(id string, gen int) error {
	d := s.db.Get(id)
	if d == nil {
		return errors.New("missing")
	}
	current := d.Generation
	if !d.ApplyDelivery(gen) {
		return ErrLateDelivery
	}
	if !s.db.Replace(d, current) {
		return ErrLateDelivery
	}
	return nil
}
func (s *DispatchService) Read(id string) *model.Dispatch { return s.db.Get(id) }
