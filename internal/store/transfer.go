package store
import("sync";"dloader/internal/model")
type TransferStore struct{mu sync.Mutex;items map[string]*model.Transfer}
func NewTransferStore()*TransferStore{return &TransferStore{items:map[string]*model.Transfer{}}}
func(s *TransferStore)Save(t *model.Transfer){if !t.Valid(){return};s.mu.Lock();defer s.mu.Unlock();s.items[t.ID]=t.Clone()}
func(s *TransferStore)Get(id string)*model.Transfer{s.mu.Lock();defer s.mu.Unlock();return s.items[id].Clone()}
func(s *TransferStore)Count()int{s.mu.Lock();defer s.mu.Unlock();return len(s.items)}
func(s *TransferStore)Replace(t *model.Transfer)bool{
 if t==nil||!t.Valid(){return false}
 s.Save(t)
 return true
}
func(s *TransferStore)Delete(id string){s.mu.Lock();defer s.mu.Unlock();delete(s.items,id)}
