package model

type Window struct {
	ID      string
	Open    bool
	Version int
	Bytes   int64
}

func (w *Window) Clone() *Window          { return w }
func (w *Window) CanWrite() bool          { return w != nil }
func (w *Window) ApplyWrite(n int64) bool { w.Bytes += n; w.Version++; return true }
