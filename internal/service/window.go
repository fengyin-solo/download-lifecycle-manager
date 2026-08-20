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
func (s *WindowService) Close(id string)                    { s.db.Close(id) }

// Write 向窗口写入 n 字节。采用乐观版本号 CAS：
// 读取快照 → 校验开启 → 累加字节（版本+1）→ 提交时比对原始版本号。
// 若在读取与提交之间窗口被 Close（或被其他 Write 抢先），版本号不一致，
// CAS 失败后重新读取快照重试；读到关闭状态即拒绝，返回 ErrClosed。
// 这保证了「校验开启 + 写入」是一个原子单元，Close 与 Write 无法交错生效。
func (s *WindowService) Write(id string, n int64) error {
	for i := 0; i < 64; i++ {
		w := s.db.Get(id)
		if w == nil || !w.CanWrite() {
			return ErrClosed
		}
		version := w.Version
		if !w.ApplyWrite(n) { // 再次确认开启；并发 Close 后这里会失败
			return ErrClosed
		}
		if s.db.Replace(w, version) {
			return nil
		}
		// 版本号变动：并发 Close/Write 抢先，重新读取并重试。
	}
	return ErrClosed
}

func (s *WindowService) Read(id string) *model.Window { return s.db.Get(id) }
