package handler

import (
	"net/http"

	"dloader/pkg/httpx"
)

// registerAnalyticsRoutes 注册下载分析报表路由。
func (s *Server) registerAnalyticsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/overview", s.downloadOverview)
	mux.HandleFunc("GET /api/stats/bandwidth", s.bandwidthByStatus)
	mux.HandleFunc("GET /api/stats/histories", s.historyStats)
	mux.HandleFunc("GET /api/stats/retries", s.retryStats)
	mux.HandleFunc("GET /api/tasks/{id}/chunks-summary", s.taskChunkSummary)
}

func (s *Server) downloadOverview(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetDownloadOverview())
}

func (s *Server) bandwidthByStatus(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetBandwidthByStatus())
}

func (s *Server) historyStats(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetHistoryStats())
}

func (s *Server) retryStats(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GetRetryStats())
}

func (s *Server) taskChunkSummary(w http.ResponseWriter, r *http.Request) {
	sum, err := s.svc.GetTaskChunkSummary(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sum)
}
