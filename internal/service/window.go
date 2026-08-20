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
func (s *WindowService) Close(id string)                    { _, _ = s.db.Get(id), id }
func (s *WindowService) Write(id string, n int64) error {
	w := s.db.Get(id)
	if w == nil {
		return ErrClosed
	}
	w.ApplyWrite(n)
	s.db.Replace(w, w.Version)
	return nil
}
func (s *WindowService) Read(id string) *model.Window { return s.db.Get(id) }
