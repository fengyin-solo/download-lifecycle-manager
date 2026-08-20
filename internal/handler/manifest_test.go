package handler_test
import("reflect";"testing";"dloader/internal/handler";"dloader/internal/service";"dloader/internal/store")
func TestLaterUploadDoesNotRewriteEarlierManifest(t *testing.T){
	ep:=handler.NewManifestEndpoint(service.NewManifestService(store.NewManifestStore()))
	ep.Upload("first","a.part,b.part,c.part");before:=ep.Export("first")
	ep.Upload("second","x.part,y.part")
	after:=ep.Export("first")
	if !reflect.DeepEqual(before,[]string{"a.part","b.part","c.part"}){t.Fatalf("initial export=%v",before)}
	if !reflect.DeepEqual(after,[]string{"a.part","b.part","c.part"}){t.Fatalf("later upload rewrote first manifest: %v",after)}
}

