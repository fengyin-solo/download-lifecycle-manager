package service

import (
	"dloader/internal/model"
	"dloader/internal/store"
	"errors"
)

var ErrClosed = errors.New("window closed")

type WindowService struct{ db *store.WindowStore }

func NewWindowService(db *store.WindowStore) *WindowService { return &WindowService{db: db} }
func (s *WindowService) Open(id string)                     { s.db.Save(&model.Window{ID: id, Open: true, Version: 1}) }
func (s *WindowService) Close(id string) {
	w := s.db.Get(id)
	if w == nil {
		return
	}
	version := w.Version
	if !w.MarkClosed() {
		return
	}
	s.db.Replace(w, version)
}
func (s *WindowService) Write(id string, n int64) error {
	w := s.db.Get(id)
	if w == nil {
		return ErrClosed
	}
	version := w.Version
	if !w.ApplyWrite(n) {
		return ErrClosed
	}
	if !s.db.Replace(w, version) {
		return ErrClosed
	}
	return nil
}
func (s *WindowService) Read(id string) *model.Window { return s.db.Get(id) }
