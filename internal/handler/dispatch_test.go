package handler_test

import (
	"dloader/internal/handler"
	"dloader/internal/service"
	"dloader/internal/store"
	"testing"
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
