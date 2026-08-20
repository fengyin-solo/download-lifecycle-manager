package store
import("sync";"dloader/internal/model")
type LeaseStore struct{mu sync.Mutex;items map[string]*model.Lease}
func NewLeaseStore()*LeaseStore{return &LeaseStore{items:map[string]*model.Lease{}}}
func(s *LeaseStore)Put(l *model.Lease){s.mu.Lock();defer s.mu.Unlock();s.items[l.ID]=l.Clone()}
func(s *LeaseStore)Get(id string)*model.Lease{s.mu.Lock();defer s.mu.Unlock();return s.items[id].Clone()}

