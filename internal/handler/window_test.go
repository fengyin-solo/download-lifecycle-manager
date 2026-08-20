package handler_test

import (
	"dloader/internal/handler"
	"dloader/internal/service"
	"dloader/internal/store"
	"testing"
)

func TestClosedWindowRejectsWrite(t *testing.T) {
	svc := service.NewWindowService(store.NewWindowStore())
	ep := handler.NewWindowEndpoint(svc)
	svc.Open("w")
	if err := ep.CloseAndWrite("w", 5); err == nil {
		t.Fatal("closed window accepted write")
	}
	if got := ep.Read("w"); got.Bytes != 0 || got.Open {
		t.Fatalf("window mutated: %+v", got)
	}
}
