package repository

import (
	"LiveOnceTestTask/internal/entity"
	"LiveOnceTestTask/internal/infrastructure/storage"
)

// taskRepository реализация TaskRepository
type taskRepository struct {
	storage *storage.InMemoryStorage
}

// NewTaskRepository создает новый репозиторий задач
func NewTaskRepository(storage *storage.InMemoryStorage) TaskRepository {
	return &taskRepository{
		storage: storage,
	}
}

// Create создает новую задачу
func (r *taskRepository) Create(task *entity.Task) error {
	return r.storage.Store(task)
}

// GetByID возвращает задачу по ID
func (r *taskRepository) GetByID(id string) (*entity.Task, error) {
	return r.storage.FindByID(id)
}

// GetAll возвращает все задачи с применением фильтров
func (r *taskRepository) GetAll(filter *entity.TaskFilter) ([]*entity.Task, error) {
	return r.storage.FindAll(filter)
}

// Update обновляет существующую задачу
func (r *taskRepository) Update(task *entity.Task) error {
	return r.storage.Update(task)
}

// Delete удаляет задачу по ID
func (r *taskRepository) Delete(id string) error {
	return r.storage.Delete(id)
}

// Count возвращает общее количество задач
func (r *taskRepository) Count() (int, error) {
	return r.storage.Count(), nil
}
