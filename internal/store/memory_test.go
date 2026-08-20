package store

import (
	"testing"
	"time"

	"dloader/internal/model"
)

func newTestTask(id, url string) *model.Task {
	now := time.Now()
	return &model.Task{
		ID: id, URL: url, FileName: "a.zip", Status: model.TaskPending,
		TotalSize: 100, MaxRetries: 3, CreatedAt: now, UpdatedAt: now,
	}
}

func newTestChunk(id, taskID string, index int) *model.Chunk {
	now := time.Now()
	return &model.Chunk{
		ID: id, TaskID: taskID, Index: index, Offset: 0, Size: 100,
		Status: model.ChunkPending, CreatedAt: now, UpdatedAt: now,
	}
}

func newTestHistory(id, taskID string) *model.History {
	return &model.History{ID: id, TaskID: taskID, Action: model.ActionCreated, CreatedAt: time.Now()}
}

func TestTaskCRUD(t *testing.T) {
	s := NewMemoryStore()
	task := newTestTask("t1", "https://example.com/a.zip")
	if err := s.CreateTask(task); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if err := s.CreateTask(newTestTask("t2", "https://example.com/a.zip")); err != ErrConflict {
		t.Fatalf("重复 URL 应返回 ErrConflict, got %v", err)
	}
	got, err := s.GetTask("t1")
	if err != nil || got.ID != "t1" {
		t.Fatalf("GetTask: got=%v err=%v", got, err)
	}
	if _, err := s.GetTask("missing"); err != ErrNotFound {
		t.Fatalf("缺失任务应返回 ErrNotFound, got %v", err)
	}
	byURL, err := s.GetTaskByURL("https://example.com/a.zip")
	if err != nil || byURL.ID != "t1" {
		t.Fatalf("GetTaskByURL: got=%v err=%v", byURL, err)
	}
	if len(s.ListTasks()) != 1 {
		t.Fatalf("ListTasks 应返回 1 条, got %d", len(s.ListTasks()))
	}

	got.Status = model.TaskDownloading
	if err := s.UpdateTask(got); err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	after, _ := s.GetTask("t1")
	if after.Status != model.TaskDownloading {
		t.Fatalf("更新后状态应变为 downloading, got %s", after.Status)
	}

	if err := s.DeleteTask("t1"); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	if _, err := s.GetTask("t1"); err != ErrNotFound {
		t.Fatalf("删除后应返回 ErrNotFound, got %v", err)
	}
}

func TestTaskUpdateConflict(t *testing.T) {
	s := NewMemoryStore()
	_ = s.CreateTask(newTestTask("t1", "https://a.com/x"))
	_ = s.CreateTask(newTestTask("t2", "https://a.com/y"))
	t2, _ := s.GetTask("t2")
	t2.URL = "https://a.com/x"
	if err := s.UpdateTask(t2); err != ErrConflict {
		t.Fatalf("更新为重复 URL 应返回 ErrConflict, got %v", err)
	}
}

func TestChunkCRUD(t *testing.T) {
	s := NewMemoryStore()
	c := newTestChunk("c1", "t1", 0)
	if err := s.CreateChunk(c); err != nil {
		t.Fatalf("CreateChunk: %v", err)
	}
	if err := s.CreateChunk(newTestChunk("c2", "t1", 0)); err != ErrConflict {
		t.Fatalf("同任务重复分片序号应返回 ErrConflict, got %v", err)
	}
	_ = s.CreateChunk(newTestChunk("c3", "t1", 1))
	byTask := s.ListChunksByTask("t1")
	if len(byTask) != 2 {
		t.Fatalf("ListChunksByTask 应返回 2 条, got %d", len(byTask))
	}
	if _, err := s.GetChunk("missing"); err != ErrNotFound {
		t.Fatalf("缺失分片应返回 ErrNotFound, got %v", err)
	}

	c, _ = s.GetChunk("c1")
	c.Status = model.ChunkCompleted
	if err := s.UpdateChunk(c); err != nil {
		t.Fatalf("UpdateChunk: %v", err)
	}
	after, _ := s.GetChunk("c1")
	if after.Status != model.ChunkCompleted {
		t.Fatalf("更新后状态应变为 completed, got %s", after.Status)
	}

	if err := s.DeleteChunk("c1"); err != nil {
		t.Fatalf("DeleteChunk: %v", err)
	}
	if len(s.ListChunks()) != 1 {
		t.Fatalf("删除后应剩 1 条, got %d", len(s.ListChunks()))
	}
}

func TestHistoryCRUD(t *testing.T) {
	s := NewMemoryStore()
	h := newTestHistory("h1", "t1")
	if err := s.CreateHistory(h); err != nil {
		t.Fatalf("CreateHistory: %v", err)
	}
	_ = s.CreateHistory(newTestHistory("h2", "t1"))
	_ = s.CreateHistory(newTestHistory("h3", "t2"))

	byTask := s.ListHistoriesByTask("t1")
	if len(byTask) != 2 {
		t.Fatalf("ListHistoriesByTask 应返回 2 条, got %d", len(byTask))
	}
	if _, err := s.GetHistory("missing"); err != ErrNotFound {
		t.Fatalf("缺失历史应返回 ErrNotFound, got %v", err)
	}
	if len(s.ListHistories()) != 3 {
		t.Fatalf("ListHistories 应返回 3 条, got %d", len(s.ListHistories()))
	}
	if err := s.DeleteHistory("h1"); err != nil {
		t.Fatalf("DeleteHistory: %v", err)
	}
	if _, err := s.GetHistory("h1"); err != ErrNotFound {
		t.Fatalf("删除后应返回 ErrNotFound, got %v", err)
	}
}

func TestDeleteMissing(t *testing.T) {
	s := NewMemoryStore()
	if err := s.DeleteTask("nope"); err != ErrNotFound {
		t.Fatalf("DeleteTask 缺失应返回 ErrNotFound, got %v", err)
	}
	if err := s.DeleteChunk("nope"); err != ErrNotFound {
		t.Fatalf("DeleteChunk 缺失应返回 ErrNotFound, got %v", err)
	}
	if err := s.DeleteHistory("nope"); err != ErrNotFound {
		t.Fatalf("DeleteHistory 缺失应返回 ErrNotFound, got %v", err)
	}
}
