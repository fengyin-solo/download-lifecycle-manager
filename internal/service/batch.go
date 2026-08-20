package service

import (
	"dloader/internal/model"
	"time"
)

type BatchResult struct {
	Total, Succeeded, Failed int
	FailedIDs                []string
}

func (s *Service) BatchRetryFailed() *BatchResult      { return &BatchResult{} }
func (s *Service) BatchPauseDownloading() *BatchResult { return &BatchResult{} }
func (s *Service) BatchDeleteCompleted() *BatchResult  { return &BatchResult{} }
func (s *Service) touchBatch(t *model.Task)            { t.UpdatedAt = time.Now() }
