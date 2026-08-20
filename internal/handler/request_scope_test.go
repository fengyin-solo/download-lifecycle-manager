package handler_test
import("testing";"dloader/internal/handler";"dloader/internal/service";"dloader/internal/store")
func TestPooledScopeDoesNotLeakTenant(t *testing.T){a:=store.NewRequestAuditStore();ep:=handler.NewScopeEndpoint(service.NewScopeService(a),a);first:=ep.Post("tenant-a","req-1",[]string{"fast"});if first.Tenant!="tenant-a"{t.Fatal(first)};second:=ep.Post("","req-2",nil);if second.Tenant!=""{t.Fatalf("anonymous request inherited %q",second.Tenant)};if second.LabelCount!=0{t.Fatalf("labels leaked: %d",second.LabelCount)}}

