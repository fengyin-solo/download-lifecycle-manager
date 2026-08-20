package handler

import "dloader/internal/service"

type DispatchEndpoint struct{ svc *service.DispatchService }

func NewDispatchEndpoint(s *service.DispatchService) *DispatchEndpoint {
	return &DispatchEndpoint{svc: s}
}

// CancelThenDeliver 模拟“任务已取消、排队结果晚到一步”的场景：
// 先取消，随后晚到的投递必须被拒绝并把结果如实透传给调用方，
// 而不是吞掉错误后仍返回成功。
func (h *DispatchEndpoint) CancelThenDeliver(id string, gen int) error {
	h.svc.Cancel(id)
	return h.svc.Deliver(id, gen)
}

func (h *DispatchEndpoint) Deliver(id string, gen int) error { return h.svc.Deliver(id, gen) }

func (h *DispatchEndpoint) State(id string) (string, int) {
	d := h.svc.Read(id)
	return d.State, d.Events
}
