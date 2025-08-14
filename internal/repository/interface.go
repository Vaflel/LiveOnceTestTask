package repository

import "LiveOnceTestTask/internal/entity"

// TaskRepository интерфейс для работы с задачами
type TaskRepository interface {
	// Create создает новую задачу
	Create(task *entity.Task) error

	// GetByID возвращает задачу по ID
	GetByID(id string) (*entity.Task, error)

	// GetAll возвращает все задачи с применением фильтров
	GetAll(filter *entity.TaskFilter) ([]*entity.Task, error)

	// Update обновляет существующую задачу
	Update(task *entity.Task) error

	// Delete удаляет задачу по ID
	Delete(id string) error

	// Count возвращает общее количество задач
	Count() (int, error)
}
