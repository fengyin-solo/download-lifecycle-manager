package store

import (
	"context"
	"sync"
	"dloader/internal/model"
)
type ContextJobStore struct{ mu sync.Mutex; jobs map[string]*model.ContextJob; owners map[string]context.Context }
func NewContextJobStore()*ContextJobStore{return &ContextJobStore{jobs:map[string]*model.ContextJob{},owners:map[string]context.Context{}}}
func(s *ContextJobStore)Put(ctx context.Context,j *model.ContextJob){s.mu.Lock();defer s.mu.Unlock();s.jobs[j.ID]=j.Clone();s.owners[j.ID]=ctx}
func(s *ContextJobStore)Get(id string)(*model.ContextJob,context.Context){s.mu.Lock();defer s.mu.Unlock();return s.jobs[id].Clone(),s.owners[id]}
func(s *ContextJobStore)Save(j *model.ContextJob){s.mu.Lock();defer s.mu.Unlock();s.jobs[j.ID]=j.Clone()}

