package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	handler2 "gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/handler"
	"gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/models"
	"gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/service"
)

func TestCreateTask_Success(t *testing.T) {
	now := time.Now()
	mockSvc := &service.MockTaskService{
		CreateTaskFn: func(ctx context.Context, urls []string) (*models.Task, error) {
			require.Len(t, urls, 2)
			return &models.Task{
				ID:        "test-id-123",
				Status:    models.StatusQueued,
				CreatedAt: now,
				URLs:      urls,
				Files:     make([]models.DownloadedFile, len(urls)),
			}, nil
		},
	}

	handler := handler2.NewTaskHandler(mockSvc)

	reqBody := `{"urls": ["https://example.com/file1.jpg", "https://example.com/file2.pdf"]}`
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()

	handler.CreateTask(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)

	var task models.Task
	if err := json.NewDecoder(rec.Body).Decode(&task); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	require.Equal(t, "test-id-123", task.ID)
	require.Equal(t, models.StatusQueued, task.Status)
	require.Len(t, task.URLs, 2)
}

func TestCreateTask_InvalidJSON(t *testing.T) {
	mockSvc := &service.MockTaskService{}
	handler := handler2.NewTaskHandler(mockSvc)

	reqBody := `{"urls": invalid json}`
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()

	handler.CreateTask(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCreateTask_EmptyURLs(t *testing.T) {
	mockSvc := &service.MockTaskService{}
	handler := handler2.NewTaskHandler(mockSvc)

	reqBody := `{"urls": []}`
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()

	handler.CreateTask(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCreateTask_ServiceError(t *testing.T) {
	mockSvc := &service.MockTaskService{
		CreateTaskFn: func(ctx context.Context, urls []string) (*models.Task, error) {
			return nil, errors.New("service error")
		},
	}
	handler := handler2.NewTaskHandler(mockSvc)

	reqBody := `{"urls": ["https://example.com/file1.jpg"]}`
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()

	handler.CreateTask(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestGetTasks_Success(t *testing.T) {
	now := time.Now()
	mockSvc := &service.MockTaskService{
		GetTasksFn: func(ctx context.Context) ([]*models.Task, error) {
			return []*models.Task{
				{
					ID:        "task-1",
					Status:    models.StatusQueued,
					CreatedAt: now,
					URLs:      []string{"https://example.com/file1.jpg"},
					Files:     []models.DownloadedFile{},
				},
				{
					ID:        "task-2",
					Status:    models.StatusCompleted,
					CreatedAt: now.Add(-1 * time.Hour),
					URLs:      []string{"https://example.com/file2.pdf"},
					Files:     []models.DownloadedFile{},
				},
			}, nil
		},
	}
	handler := handler2.NewTaskHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rec := httptest.NewRecorder()

	handler.GetTasks(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var tasks []*models.Task
	if err := json.NewDecoder(rec.Body).Decode(&tasks); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	require.Len(t, tasks, 2)
}

func TestGetTasks_ServiceError(t *testing.T) {
	mockSvc := &service.MockTaskService{
		GetTasksFn: func(ctx context.Context) ([]*models.Task, error) {
			return nil, errors.New("database error")
		},
	}
	handler := handler2.NewTaskHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rec := httptest.NewRecorder()

	handler.GetTasks(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestGetTaskByID_Success(t *testing.T) {
	now := time.Now()
	mockSvc := &service.MockTaskService{
		GetTaskByIDFn: func(ctx context.Context, id string) (*models.Task, error) {
			if id != "test-id" {
				t.Errorf("expected id 'test-id', got '%s'", id)
			}
			return &models.Task{
				ID:        "test-id",
				Status:    models.StatusInProgress,
				CreatedAt: now,
				URLs:      []string{"https://example.com/file1.jpg"},
				Files:     []models.DownloadedFile{},
			}, nil
		},
	}
	handler := handler2.NewTaskHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/tasks/test-id", nil)
	req.SetPathValue("id", "test-id")
	rec := httptest.NewRecorder()

	handler.GetTaskByID(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var task models.Task
	if err := json.NewDecoder(rec.Body).Decode(&task); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if task.ID != "test-id" {
		t.Errorf("expected task ID 'test-id', got '%s'", task.ID)
	}
	if task.Status != models.StatusInProgress {
		t.Errorf("expected status in_progress, got %s", task.Status)
	}
}

func TestGetTaskByID_EmptyID(t *testing.T) {
	mockSvc := &service.MockTaskService{}
	handler := handler2.NewTaskHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/tasks/", nil)
	req.SetPathValue("id", "")
	rec := httptest.NewRecorder()

	handler.GetTaskByID(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestGetTaskByID_NotFound(t *testing.T) {
	mockSvc := &service.MockTaskService{
		GetTaskByIDFn: func(ctx context.Context, id string) (*models.Task, error) {
			return nil, errors.New("not found")
		},
	}
	handler := handler2.NewTaskHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/tasks/nonexistent", nil)
	req.SetPathValue("id", "nonexistent")
	rec := httptest.NewRecorder()

	handler.GetTaskByID(rec, req)

	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestGetTaskByID_NilTask(t *testing.T) {
	mockSvc := &service.MockTaskService{
		GetTaskByIDFn: func(ctx context.Context, id string) (*models.Task, error) {
			return nil, nil
		},
	}
	handler := handler2.NewTaskHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/tasks/test-id", nil)
	req.SetPathValue("id", "test-id")
	rec := httptest.NewRecorder()

	handler.GetTaskByID(rec, req)

	require.Equal(t, http.StatusNotFound, rec.Code)
}
