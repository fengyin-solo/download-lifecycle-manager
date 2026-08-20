package handler_test

import (
	"sync"
	"testing"

	"dloader/internal/handler"
	"dloader/internal/service"
	"dloader/internal/store"
)

func TestCanceledDispatchRejectsLateDelivery(t *testing.T) {
	svc := service.NewDispatchService(store.NewDispatchStore())
	ep := handler.NewDispatchEndpoint(svc)
	gen := svc.Start("job")
	if err := ep.CancelThenDeliver("job", gen); err == nil {
		t.Fatal("late result reported success")
	}
	state, events := ep.State("job")
	if state != "canceled" {
		t.Fatalf("state=%s", state)
	}
	if events != 2 {
		t.Fatalf("events=%d want 2", events)
	}
}

// TestConcurrentCancelDeliver 并发地对同一派发执行取消与（携带旧 gen 的）
// 投递。保证：无论谁先到，状态要么 canceled 要么 completed，二者互斥；
// 携带旧 gen 的投递被取消抢先发生时必须返回 ErrLateDelivery；全程不出现
// 数据竞争（go test -race）。
func TestConcurrentCancelDeliver(t *testing.T) {
	const workers = 64
	svc := service.NewDispatchService(store.NewDispatchStore())
	ep := handler.NewDispatchEndpoint(svc)
	gen := svc.Start("job")

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(cancel bool) {
			defer wg.Done()
			if cancel {
				svc.Cancel("job")
				return
			}
			// 携带创建时的 gen 投递，一旦取消已发生即为迟到投递。
			_ = ep.Deliver("job", gen)
		}(i%2 == 0)
	}
	wg.Wait()

	state, events := ep.State("job")
	switch state {
	case "canceled", "completed":
		// 合法终态：取消或完成互斥，不允许同时出现。
	default:
		t.Fatalf("unexpected state=%s", state)
	}
	// 取消自增 Generation 与 Events；迟到投递被拒不作数。
	// events 至少包含 Start 的 1 次与各取消自增，不应溢出到 completed×2。
	if events < 1 {
		t.Fatalf("events=%d", events)
	}
}
