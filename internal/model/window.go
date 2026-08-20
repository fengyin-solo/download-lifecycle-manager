package model

type Window struct {
	ID      string
	Open    bool
	Version int
	Bytes   int64
}

func (w *Window) Clone() *Window {
	if w == nil {
		return nil
	}
	cp := *w
	return &cp
}
func (w *Window) CanWrite() bool {
	return w != nil && w.Open
}
func (w *Window) ApplyWrite(n int64) bool {
	if !w.CanWrite() || n <= 0 {
		return false
	}
	w.Bytes += n
	w.Version++
	return true
}
func (w *Window) MarkClosed() bool {
	if w == nil || !w.Open {
		return false
	}
	w.Open = false
	w.Version++
	return true
}
