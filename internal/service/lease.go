package service
import("errors";"dloader/internal/model";"dloader/internal/store")
var ErrLeaseStale=errors.New("stale lease")
type LeaseService struct{db *store.LeaseStore}
func NewLeaseService(db *store.LeaseStore)*LeaseService{return &LeaseService{db:db}}
func(s *LeaseService)Acquire(id,owner string)*model.Lease{l:=s.db.Get(id);if l==nil{l=&model.Lease{ID:id}};l.Owner=owner;l.Epoch++;s.db.Put(l);return l}
func(s *LeaseService)Release(id,owner string)error{l:=s.db.Get(id);if l==nil||l.Owner!=owner{return ErrLeaseStale};l.Owner="";s.db.Put(l);return nil}
func(s *LeaseService)Read(id string)*model.Lease{return s.db.Get(id)}

