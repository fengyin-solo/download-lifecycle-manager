package service
import("errors";"dloader/internal/model";"dloader/internal/store")
var ErrInvalidTransition=errors.New("invalid transition")
type TransferService struct{db *store.TransferStore}
func NewTransferService(db *store.TransferStore)*TransferService{return &TransferService{db:db}}
func(s *TransferService)Create(id string)*model.Transfer{t:=&model.Transfer{ID:id,State:"queued"};s.db.Save(t);return t}
func(s *TransferService)Start(id string)error{t:=s.db.Get(id);if t==nil{return errors.New("missing")};if t.State!="queued"{return ErrInvalidTransition};t.State="running";s.db.Save(t);return nil}
func(s *TransferService)Finish(id string,bytes int64)error{t:=s.db.Get(id);if t==nil{return errors.New("missing")};t.Bytes+=bytes;t.State="done";s.db.Save(t);return nil}
func(s *TransferService)Retry(id string)error{
 t:=s.db.Get(id)
 if t==nil{return errors.New("missing")}
 if !t.QueueRetry(){return ErrInvalidTransition}
 if !s.db.Replace(t){return errors.New("persist retry")}
 return nil
}
func(s *TransferService)CanRetry(id string)bool{
 t:=s.db.Get(id)
 return t!=nil&&t.CanRetry()
}
func(s *TransferService)Read(id string)*model.Transfer{return s.db.Get(id)}
