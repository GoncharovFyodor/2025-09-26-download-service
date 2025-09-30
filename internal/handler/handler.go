package handler

import (
	"encoding/json"
	"net/http"

	"gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/service"
)

type TaskHandler struct {
	svc service.TaskService
}

func NewTaskHandler(svc service.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

type createTaskRequest struct {
	URLs []string `json:"urls"`
}

// CreateTask godoc
// @Summary Create a new download task
// @Description Create a new task to download files from provided URLs
// @Tags tasks
// @Accept json
// @Produce json
// @Param body body createTaskRequest true "URLs to download"
// @Success 201 {object} models.Task "Task created"
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/v1/tasks [post]
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "недействительный json: %v", err)
		return
	}
	if len(req.URLs) == 0 {
		httpError(w, http.StatusBadRequest, "передан пустой список url")
		return
	}
	task, err := h.svc.CreateTask(r.Context(), req.URLs)
	if err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

// GetTasks godoc
// @Summary Get list of all download tasks
// @Description Get a list of all download tasks with their current status
// @Tags tasks
// @Accept json
// @Produce json
// @Success 200 {array} models.Task "List of tasks"
// @Failure 500 {object} map[string]string "Internal error"
// @Router /api/v1/tasks [get]
func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.svc.GetTasks(r.Context())
	if err != nil {
		httpError(w, http.StatusInternalServerError, "не удалось получить задачи: %v", err)
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

// GetTaskByID godoc
// @Summary Get task by ID
// @Description Get detailed information about a specific download task
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path string true "Task ID"
// @Success 200 {object} models.Task "Task details"
// @Failure 400 {object} map[string]string "Invalid ID"
// @Failure 404 {object} map[string]string "Task not found"
// @Router /api/v1/tasks/{id} [get]
func (h *TaskHandler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httpError(w, http.StatusBadRequest, "не указан id")
		return
	}
	task, err := h.svc.GetTaskByID(r.Context(), id)
	if err != nil || task == nil {
		httpError(w, http.StatusNotFound, "не найдено")
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
