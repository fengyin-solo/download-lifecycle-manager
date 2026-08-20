package handler_test
import("testing";"dloader/internal/handler";"dloader/internal/service";"dloader/internal/store")
func TestDoneTransferCannotStartAgain(t *testing.T){svc:=service.NewTransferService(store.NewTransferStore());ep:=handler.NewTransferEndpoint(svc);svc.Create("job");if err:=ep.Run("job");err!=nil{t.Fatal(err)};if err:=ep.Retry("job");err==nil{t.Fatal("done transfer was retried")};if ep.State("job")!="done"{t.Fatal("rejected retry changed completed state")}}
