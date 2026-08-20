package store
import("sync";"dloader/internal/model")
type TransferStore struct{mu sync.Mutex;items map[string]*model.Transfer}
func NewTransferStore()*TransferStore{return &TransferStore{items:map[string]*model.Transfer{}}}
func(s *TransferStore)Save(t *model.Transfer){s.mu.Lock();defer s.mu.Unlock();s.items[t.ID]=t.Clone()}
func(s *TransferStore)Get(id string)*model.Transfer{s.mu.Lock();defer s.mu.Unlock();return s.items[id].Clone()}
func(s *TransferStore)Delete(id string){s.mu.Lock();defer s.mu.Unlock();delete(s.items,id)}

