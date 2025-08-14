package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"LiveOnceTestTask/internal/entity"
	"LiveOnceTestTask/internal/usecase"
)

// TaskHandler обработчик HTTP запросов для задач
type TaskHandler struct {
	taskUseCase usecase.TaskUseCase
}

// NewTaskHandler создает новый обработчик задач
func NewTaskHandler(taskUseCase usecase.TaskUseCase) *TaskHandler {
	return &TaskHandler{
		taskUseCase: taskUseCase,
	}
}

// ErrorResponse представляет ответ об ошибке
type ErrorResponse struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// CreateTask обрабатывает POST /tasks
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}

	var req entity.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "invalid_json", "Invalid JSON format")
		return
	}

	task, err := h.taskUseCase.CreateTask(&req)
	if err != nil {
		switch err {
		case entity.ErrTaskTitleRequired, entity.ErrTaskDescriptionRequired,
			entity.ErrInvalidTaskStatus, entity.ErrInvalidTaskPriority:
			h.writeErrorResponse(w, http.StatusBadRequest, "validation_error", err.Error())
		default:
			h.writeErrorResponse(w, http.StatusInternalServerError, "internal_error", "Internal server error")
		}
		return
	}

	h.writeJSONResponse(w, http.StatusCreated, task)
}

// GetTask обрабатывает GET /tasks/{id}
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}

	// Извлекаем ID из URL path
	path := strings.TrimPrefix(r.URL.Path, "/tasks/")
	if path == "" || path == r.URL.Path {
		h.writeErrorResponse(w, http.StatusBadRequest, "invalid_path", "Task ID is required")
		return
	}

	// Убираем возможные дополнительные слэши
	taskID := strings.Split(path, "/")[0]
	if taskID == "" {
		h.writeErrorResponse(w, http.StatusBadRequest, "invalid_task_id", "Task ID cannot be empty")
		return
	}

	task, err := h.taskUseCase.GetTask(taskID)
	if err != nil {
		switch err {
		case entity.ErrTaskNotFound:
			h.writeErrorResponse(w, http.StatusNotFound, "task_not_found", "Task not found")
		case entity.ErrTaskIDRequired:
			h.writeErrorResponse(w, http.StatusBadRequest, "invalid_task_id", err.Error())
		default:
			h.writeErrorResponse(w, http.StatusInternalServerError, "internal_error", "Internal server error")
		}
		return
	}

	h.writeJSONResponse(w, http.StatusOK, task)
}

// ListTasks обрабатывает GET /tasks
func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}

	// Парсим query параметры для фильтрации
	filter := &entity.TaskFilter{}

	if status := r.URL.Query().Get("status"); status != "" {
		taskStatus := entity.TaskStatus(status)
		if !entity.IsValidStatus(taskStatus) {
			h.writeErrorResponse(w, http.StatusBadRequest, "invalid_status", "Invalid task status")
			return
		}
		filter.Status = &taskStatus
	}

	if priority := r.URL.Query().Get("priority"); priority != "" {
		taskPriority := entity.Priority(priority)
		if !entity.IsValidPriority(taskPriority) {
			h.writeErrorResponse(w, http.StatusBadRequest, "invalid_priority", "Invalid task priority")
			return
		}
		filter.Priority = &taskPriority
	}

	if tag := r.URL.Query().Get("tag"); tag != "" {
		filter.Tag = &tag
	}

	// Если все фильтры пустые, передаем nil
	if filter.Status == nil && filter.Priority == nil && filter.Tag == nil {
		filter = nil
	}

	tasks, err := h.taskUseCase.ListTasks(filter)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "internal_error", "Internal server error")
		return
	}

	h.writeJSONResponse(w, http.StatusOK, tasks)
}

// GetStatuses обрабатывает GET /tasks/statuses
func (h *TaskHandler) GetStatuses(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}

	statuses := h.taskUseCase.GetStatuses()
	h.writeJSONResponse(w, http.StatusOK, statuses)
}

// GetPriorities обрабатывает GET /tasks/priorities
func (h *TaskHandler) GetPriorities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
		return
	}

	priorities := h.taskUseCase.GetPriorities()
	h.writeJSONResponse(w, http.StatusOK, priorities)
}

// writeJSONResponse записывает JSON ответ
func (h *TaskHandler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Если не удалось записать ответ, логируем ошибку
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// writeErrorResponse записывает ответ об ошибке
func (h *TaskHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, errorType, message string) {
	errorResp := ErrorResponse{
		Type:    errorType,
		Message: message,
	}
	h.writeJSONResponse(w, statusCode, errorResp)
}
