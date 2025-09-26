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

func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.svc.GetTasks(r.Context())
	if err != nil {
		httpError(w, http.StatusInternalServerError, "не удалось получить задачи: %v", err)
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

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
