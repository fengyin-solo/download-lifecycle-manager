package store
import("sync";"dloader/internal/model")
type RetryTicketStore struct{mu sync.Mutex;items map[string]*model.RetryTicket}
func NewRetryTicketStore()*RetryTicketStore{return &RetryTicketStore{items:map[string]*model.RetryTicket{}}}
func(s *RetryTicketStore)Save(t *model.RetryTicket){s.mu.Lock();defer s.mu.Unlock();s.items[t.ID]=t.Clone()}
func(s *RetryTicketStore)Get(id string)*model.RetryTicket{s.mu.Lock();defer s.mu.Unlock();return s.items[id].Clone()}

