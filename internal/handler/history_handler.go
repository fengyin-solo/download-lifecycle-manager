package handler

import (
	"net/http"

	"dloader/internal/model"
	"dloader/pkg/httpx"
)

func (s *Server) registerHistoryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/histories", s.listHistories)
	mux.HandleFunc("GET /api/histories/{id}", s.getHistory)
}

func (s *Server) listHistories(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.HistoryFilter{
		TaskID: r.URL.Query().Get("task_id"),
		Action: r.URL.Query().Get("action"),
	}
	items, total, err := s.svc.ListHistories(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getHistory(w http.ResponseWriter, r *http.Request) {
	h, err := s.svc.GetHistory(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, h)
}

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/tasks", s.taskStats)
	mux.HandleFunc("GET /api/stats/chunks", s.chunkStats)
}

func (s *Server) taskStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.TaskStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) chunkStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.ChunkStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}
