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
func (b *Batch) CanCommit() bool {
	if b == nil || b.ID == "" || b.Committed {
		return false
	}
	return len(b.Items) > 0
}
func (b *Batch) MarkCommitted() bool {
	if !b.CanCommit() {
		return false
	}
	b.Committed = true
	return true
}
