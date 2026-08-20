package handler_test

import (
	"dloader/internal/handler"
	"dloader/internal/service"
	"dloader/internal/store"
	"testing"
)

func TestFailedCommitLeavesBatchUncommitted(t *testing.T) {
	svc := service.NewCommitBatchService(store.NewBatchStore())
	svc.Prepare("b", []string{"a", "b"})
	ep := handler.NewBatchEndpoint(svc)
	if err := ep.Commit("b", true); err == nil {
		t.Fatal("want commit error")
	}
	if svc.Read("b").Committed {
		t.Fatal("failed commit published committed state")
	}
}
