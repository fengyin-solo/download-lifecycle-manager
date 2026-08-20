package handler

import (
	"net/http"

	"dloader/internal/model"
	"dloader/pkg/httpx"
)

func (s *Server) registerChunkRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/chunks", s.createChunk)
	mux.HandleFunc("GET /api/chunks", s.listChunks)
	mux.HandleFunc("GET /api/chunks/{id}", s.getChunk)
	mux.HandleFunc("PUT /api/chunks/{id}", s.updateChunk)
	mux.HandleFunc("DELETE /api/chunks/{id}", s.deleteChunk)
}

type createChunkRequest struct {
	TaskID string `json:"task_id"`
	Index  int    `json:"index"`
	Offset int64  `json:"offset"`
	Size   int64  `json:"size"`
}

func (s *Server) createChunk(w http.ResponseWriter, r *http.Request) {
	var req createChunkRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateChunk(req.TaskID, req.Index, req.Offset, req.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listChunks(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ChunkFilter{
		TaskID: r.URL.Query().Get("task_id"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListChunks(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getChunk(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetChunk(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateChunkRequest struct {
	Downloaded int64  `json:"downloaded"`
	Status     string `json:"status"`
}

func (s *Server) updateChunk(w http.ResponseWriter, r *http.Request) {
	var req updateChunkRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateChunk(r.PathValue("id"), req.Downloaded, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteChunk(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteChunk(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
