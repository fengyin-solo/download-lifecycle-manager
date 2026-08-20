package model

type Window struct {
	ID      string
	Open    bool
	Version int
	Bytes   int64
}

// Clone 返回窗口的深拷贝，避免调用方在锁外直接修改存储中的对象。
func (w *Window) Clone() *Window {
	if w == nil {
		return nil
	}
	cp := *w
	return &cp
}

// CanWrite 判断窗口当前是否允许写入：必须存在且处于开启状态。
func (w *Window) CanWrite() bool { return w != nil && w.Open }

// ApplyWrite 累加字节数并递增版本号；窗口已关闭则拒绝写入并返回 false。
func (w *Window) ApplyWrite(n int64) bool {
	if w == nil || !w.Open {
		return false
	}
	w.Bytes += n
	w.Version++
	return true
}
