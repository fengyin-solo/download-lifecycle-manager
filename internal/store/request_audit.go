package store
import"sync"
type AuditEntry struct{Tenant,RequestID string;LabelCount int}
type RequestAuditStore struct{mu sync.Mutex;entries []AuditEntry}
func NewRequestAuditStore()*RequestAuditStore{return &RequestAuditStore{}}
func(s *RequestAuditStore)Add(e AuditEntry){s.mu.Lock();defer s.mu.Unlock();s.entries=append(s.entries,e)}
func(s *RequestAuditStore)Last()AuditEntry{s.mu.Lock();defer s.mu.Unlock();return s.entries[len(s.entries)-1]}

