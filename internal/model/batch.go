package model

type Batch struct {
	ID        string
	Items     []string
	Committed bool
}

func (b *Batch) Clone() *Batch {
	if b == nil {
		return nil
	}
	return &Batch{ID: b.ID, Items: append([]string(nil), b.Items...), Committed: b.Committed}
}
func (b *Batch) CanCommit() bool     { return b != nil }
func (b *Batch) MarkCommitted() bool { b.Committed = true; return true }
