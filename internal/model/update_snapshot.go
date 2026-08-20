package model

type UpdateSnapshot struct { ID, Label string; Revision int }

func (s *UpdateSnapshot) Clone() *UpdateSnapshot {
	if s == nil { return nil }
	cp := *s
	return &cp
}

