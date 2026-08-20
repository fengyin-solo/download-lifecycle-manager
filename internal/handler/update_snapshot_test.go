package handler_test

import (
	"errors"
	"testing"
	"dloader/internal/handler"
	"dloader/internal/service"
	"dloader/internal/store"
)

func TestRejectedRenameKeepsPublishedSnapshot(t *testing.T) {
	db:=store.NewSnapshotStore(); svc:=service.NewSnapshotService(db); ep:=handler.NewSnapshotEndpoint(svc)
	svc.Create("job-1","release.zip")
	if err:=svc.Rename("job-1",""); !errors.Is(err,service.ErrEmptyLabel) { t.Fatalf("want validation error, got %v",err) }
	got,err:=ep.RenameThenRead("job-1","release-v2.zip"); if err!=nil { t.Fatal(err) }
	if got.Label!="release-v2.zip" { t.Fatalf("later rename returned %q",got.Label) }
	if got.Revision!=2 { t.Fatalf("rejected rename leaked revision; got %d want 2",got.Revision) }
}

