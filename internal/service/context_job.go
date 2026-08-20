package service

import (
	"context"
	"errors"
	"dloader/internal/model"
	"dloader/internal/store"
)
var ErrDispatchCanceled=errors.New("dispatch canceled")
type ContextJobService struct{db *store.ContextJobStore}
func NewContextJobService(db *store.ContextJobStore)*ContextJobService{return &ContextJobService{db:db}}
func(s *ContextJobService)Submit(ctx context.Context,id string){s.db.Put(ctx,&model.ContextJob{ID:id,State:"queued"})}
func(s *ContextJobService)Retry(ctx context.Context,id string)(*model.ContextJob,error){
	j,owner:=s.db.Get(id); if j==nil{return nil,errors.New("missing job")}
	runctx:=ctx
	if owner!=nil { runctx=owner }
	select{case <-runctx.Done(): return j,ErrDispatchCanceled;default:}
	j.Attempts++;j.State="running";s.db.Save(j);return j,nil
}

