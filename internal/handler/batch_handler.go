package handler

import (
	"net/http"

	"dloader/pkg/httpx"
)

// registerBatchRoutes 注册批量操作路由。
func (s *Server) registerBatchRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/tasks/batch-retry", s.batchRetryFailed)
	mux.HandleFunc("POST /api/tasks/batch-pause", s.batchPauseDownloading)
	mux.HandleFunc("POST /api/tasks/batch-delete-completed", s.batchDeleteCompleted)
}

func (s *Server) batchRetryFailed(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.BatchRetryFailed())
}

func (s *Server) batchPauseDownloading(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.BatchPauseDownloading())
}

func (s *Server) batchDeleteCompleted(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.BatchDeleteCompleted())
}
