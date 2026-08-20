package service
import("errors";"dloader/internal/model";"dloader/internal/store")
var ErrRetryLimit=errors.New("retry limit reached")
type RetryTicketService struct{db *store.RetryTicketStore;max int}
func NewRetryTicketService(db *store.RetryTicketStore,max int)*RetryTicketService{return &RetryTicketService{db:db,max:max}}
func(s *RetryTicketService)Fail(id string,err error){t:=s.db.Get(id);if t==nil{t=&model.RetryTicket{ID:id,Status:"running"}};t.Status="failed";t.Count++;t.LastError=err.Error();s.db.Save(t)}
func(s *RetryTicketService)Retry(id string)error{t:=s.db.Get(id);if t==nil{return errors.New("missing")};if t.Count>=s.max{return errors.New(ErrRetryLimit.Error())};t.Status="running";t.LastError="";s.db.Save(t);return nil}
func(s *RetryTicketService)Read(id string)*model.RetryTicket{return s.db.Get(id)}
