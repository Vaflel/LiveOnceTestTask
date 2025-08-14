package entity

import (
	"time"
)

// TaskStatus представляет статус задачи
type TaskStatus string

const (
	StatusNew        TaskStatus = "new"
	StatusInProgress TaskStatus = "in_progress"
	StatusCompleted  TaskStatus = "completed"
	StatusCancelled  TaskStatus = "cancelled"
	StatusOnHold     TaskStatus = "on_hold"
)

// ValidStatuses содержит все доступные статусы
var ValidStatuses = []TaskStatus{
	StatusNew,
	StatusInProgress,
	StatusCompleted,
	StatusCancelled,
	StatusOnHold,
}

// IsValidStatus проверяет валидность статуса
func IsValidStatus(status TaskStatus) bool {
	for _, validStatus := range ValidStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}

// Priority представляет приоритет задачи
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

// ValidPriorities содержит все доступные приоритеты
var ValidPriorities = []Priority{
	PriorityLow,
	PriorityMedium,
	PriorityHigh,
}

// IsValidPriority проверяет валидность приоритета
func IsValidPriority(priority Priority) bool {
	for _, validPriority := range ValidPriorities {
		if priority == validPriority {
			return true
		}
	}
	return false
}

// Task представляет задачу в системе
type Task struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	Priority    Priority   `json:"priority"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	Tags        []string   `json:"tags,omitempty"`
}

// CreateTaskRequest представляет запрос на создание задачи
type CreateTaskRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	Priority    Priority   `json:"priority"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	Tags        []string   `json:"tags,omitempty"`
}

// Validate валидирует запрос на создание задачи
func (r *CreateTaskRequest) Validate() error {
	if r.Title == "" {
		return ErrTaskTitleRequired
	}
	if r.Description == "" {
		return ErrTaskDescriptionRequired
	}
	if !IsValidStatus(r.Status) {
		return ErrInvalidTaskStatus
	}
	if r.Priority != "" && !IsValidPriority(r.Priority) {
		return ErrInvalidTaskPriority
	}
	if r.Priority == "" {
		r.Priority = PriorityMedium // дефолтный приоритет
	}
	return nil
}

// TaskFilter представляет фильтры для поиска задач
type TaskFilter struct {
	Status   *TaskStatus
	Priority *Priority
	Tag      *string
}
