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

// Cancel 取消派发：自增 Generation，使后续携带旧 Generation 的投递作废。
// 经 Mutate 在持锁下原子执行，避免与并发的 Deliver 互相穿插。
func (s *DispatchService) Cancel(id string) {
	s.db.Mutate(id, func(d *model.Dispatch) {
		d.Cancel()
	})
}

// Deliver 投递结果。携带的 gen 早于当前 Generation（说明取消已先行发生）
// 时作废本次投递，返回 ErrLateDelivery，且不改动状态、不写“完成”。
func (s *DispatchService) Deliver(id string, gen int) error {
	applied := false
	_, ok := s.db.Mutate(id, func(d *model.Dispatch) {
		applied = d.ApplyDelivery(gen)
	})
	if !ok {
		return errors.New("missing")
	}
	if !applied {
		return ErrLateDelivery
	}
	return nil
}

func (s *DispatchService) Read(id string) *model.Dispatch { return s.db.Get(id) }
