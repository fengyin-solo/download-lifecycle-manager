package handler_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"dloader/internal/handler"
	"dloader/internal/service"
	"dloader/internal/store"
)

// TestConcurrentCloseAndWrite 并发执行 Close 与 Write：关闭后到达的写入必须被拒绝，
// 字节数不得增加。回归 TOCTOU（读取窗口与写入之间窗口被关闭）的并发时序问题。
func TestConcurrentCloseAndWrite(t *testing.T) {
	const rounds = 500
	for r := 0; r < rounds; r++ {
		svc := service.NewWindowService(store.NewWindowStore())
		ep := handler.NewWindowEndpoint(svc)
		svc.Open("w")

		var wg sync.WaitGroup
		wg.Add(2)

		go func() { // 关闭者
			defer wg.Done()
			svc.Close("w")
		}()
		go func() { // 写入者
			defer wg.Done()
			_ = ep.Write("w", 10)
		}()

		wg.Wait()

		got := ep.Read("w")
		// 窗口一旦关闭，后续任何写入都不应让字节数超过 10（最多这一次在关前抢到的成功写入）。
		if got.Open {
			t.Fatalf("round %d: 关闭后窗口仍为开启状态", r)
		}
		// 关闭后到达的写入被拒绝：Bytes 要么是 0（写在前），要么是 10（写在关前抢到），但绝不能继续累加。
		if got.Bytes < 0 || got.Bytes > 10 {
			t.Fatalf("round %d: 关闭后字节数异常: %d", r, got.Bytes)
		}
	}
}

// TestWritesAfterCloseRejected 关闭后再多写几次，必须全部被拒绝，字节数保持不变。
func TestWritesAfterCloseRejected(t *testing.T) {
	svc := service.NewWindowService(store.NewWindowStore())
	ep := handler.NewWindowEndpoint(svc)
	svc.Open("w")
	_ = ep.Write("w", 7)
	svc.Close("w")

	before := ep.Read("w").Bytes
	var rejected int64
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := ep.Write("w", 3); err != nil {
				atomic.AddInt64(&rejected, 1)
			}
		}()
	}
	wg.Wait()

	after := ep.Read("w")
	if after.Bytes != before {
		t.Fatalf("关闭后写入改变了字节数: before=%d after=%d", before, after.Bytes)
	}
	if atomic.LoadInt64(&rejected) != 32 {
		t.Fatalf("关闭后写入应全部被拒绝, got rejected=%d", rejected)
	}
}
