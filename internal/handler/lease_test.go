package handler_test
import("testing";"dloader/internal/handler";"dloader/internal/service";"dloader/internal/store")
func TestReleaseDoesNotEraseNewOwner(t *testing.T){ep:=handler.NewLeaseEndpoint(service.NewLeaseService(store.NewLeaseStore()));ep.Acquire("r","worker-a");ep.Acquire("r","worker-b");if err:=ep.Release("r","worker-a");err==nil{t.Fatal("stale owner released active lease")};if ep.Read("r").Owner!="worker-b"{t.Fatal("new owner lost")}}

