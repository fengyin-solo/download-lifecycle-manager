package handler_test
import("errors";"testing";"dloader/internal/handler";"dloader/internal/service";"dloader/internal/store")
func TestFailedRetryClearsOldError(t *testing.T){
	ep:=handler.NewRetryEndpoint(service.NewRetryTicketService(store.NewRetryTicketStore(),3))
	ep.Fail("job",errors.New("network timeout"));if err:=ep.Retry("job");err!=nil{t.Fatal(err)}
	ep.Fail("job",errors.New("checksum mismatch"));if err:=ep.Retry("job");err!=nil{t.Fatal(err)}
	ep.Fail("job",errors.New("disk full"))
	err:=ep.Retry("job")
	if !handler.IsLimit(err){t.Fatalf("limit response was not classifiable: %v",err)}
}
