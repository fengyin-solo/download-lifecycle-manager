package handler
import("dloader/internal/service";"dloader/internal/store")
type TransferEndpoint struct{svc *service.TransferService}
func NewTransferEndpoint(s *service.TransferService)*TransferEndpoint{return &TransferEndpoint{svc:s}}
func(h *TransferEndpoint)Run(id string)error{if err:=h.svc.Start(id);err!=nil{return err};if err:=h.svc.Finish(id,10);err!=nil{return err};return nil}
func(h *TransferEndpoint)Retry(id string)error{
 if !h.svc.CanRetry(id){return service.ErrInvalidTransition}
 return h.svc.Retry(id)
}
func(h *TransferEndpoint)CanRetry(id string)bool{return h.svc.CanRetry(id)}
func(h *TransferEndpoint)State(id string)string{t:=h.svc.Read(id);if t==nil{return ""};return t.State}
var _ = store.ErrNotFound
