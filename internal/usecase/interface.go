package usecase

import "LiveOnceTestTask/internal/entity"

// TaskUseCase интерфейс для бизнес-логики работы с задачами
type TaskUseCase interface {
	// CreateTask создает новую задачу
	CreateTask(req *entity.CreateTaskRequest) (*entity.Task, error)

	// GetTask возвращает задачу по ID
	GetTask(id string) (*entity.Task, error)

	// ListTasks возвращает список задач с фильтрацией
	ListTasks(filter *entity.TaskFilter) ([]*entity.Task, error)

	// GetStatuses возвращает список доступных статусов
	GetStatuses() []entity.TaskStatus

	// GetPriorities возвращает список доступных приоритетов
	GetPriorities() []entity.Priority
}
