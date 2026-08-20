package handler
import("errors";"dloader/internal/service")
type RetryEndpoint struct{svc *service.RetryTicketService}
func NewRetryEndpoint(s *service.RetryTicketService)*RetryEndpoint{return &RetryEndpoint{svc:s}}
func(h *RetryEndpoint)Fail(id string,err error){h.svc.Fail(id,err)}
func(h *RetryEndpoint)Retry(id string)error{return h.svc.Retry(id)}
func IsLimit(err error)bool{return errors.Is(err,service.ErrRetryLimit)}

