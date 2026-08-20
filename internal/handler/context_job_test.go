package handler_test
import("context";"errors";"testing";"dloader/internal/handler";"dloader/internal/service";"dloader/internal/store")
func TestRetryUsesCurrentRequestLifetime(t *testing.T){
	db:=store.NewContextJobStore();svc:=service.NewContextJobService(db);ep:=handler.NewContextJobEndpoint(svc)
	first,cancel:=context.WithCancel(context.Background());svc.Submit(first,"job-ctx");cancel()
	got,err:=ep.Retry(context.Background(),"job-ctx")
	if errors.Is(err,service.ErrDispatchCanceled){t.Fatalf("new request inherited canceled owner")}
	if err!=nil{t.Fatal(err)}
	if got.State!="running"||got.Attempts!=1{t.Fatalf("retry state=%s attempts=%d",got.State,got.Attempts)}
}

