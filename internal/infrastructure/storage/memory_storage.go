package storage

import (
	"LiveOnceTestTask/internal/entity"
	"sync"
)

// InMemoryStorage представляет in-memory хранилище
type InMemoryStorage struct {
	tasks map[string]*entity.Task
	mutex sync.RWMutex
}

// NewInMemoryStorage создает новое in-memory хранилище
func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		tasks: make(map[string]*entity.Task),
		mutex: sync.RWMutex{},
	}
}

// Store сохраняет задачу
func (s *InMemoryStorage) Store(task *entity.Task) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.tasks[task.ID] = task
	return nil
}

// FindByID находит задачу по ID
func (s *InMemoryStorage) FindByID(id string) (*entity.Task, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil, entity.ErrTaskNotFound
	}

	// Возвращаем копию задачи для безопасности
	taskCopy := *task
	if task.Tags != nil {
		taskCopy.Tags = make([]string, len(task.Tags))
		copy(taskCopy.Tags, task.Tags)
	}

	return &taskCopy, nil
}

// FindAll возвращает все задачи с применением фильтров
func (s *InMemoryStorage) FindAll(filter *entity.TaskFilter) ([]*entity.Task, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var result []*entity.Task

	for _, task := range s.tasks {
		if s.matchesFilter(task, filter) {
			// Создаем копию задачи
			taskCopy := *task
			if task.Tags != nil {
				taskCopy.Tags = make([]string, len(task.Tags))
				copy(taskCopy.Tags, task.Tags)
			}
			result = append(result, &taskCopy)
		}
	}

	return result, nil
}

// Update обновляет задачу
func (s *InMemoryStorage) Update(task *entity.Task) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.tasks[task.ID]; !exists {
		return entity.ErrTaskNotFound
	}

	s.tasks[task.ID] = task
	return nil
}

// Delete удаляет задачу по ID
func (s *InMemoryStorage) Delete(id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return entity.ErrTaskNotFound
	}

	delete(s.tasks, id)
	return nil
}

// Count возвращает общее количество задач
func (s *InMemoryStorage) Count() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return len(s.tasks)
}

// matchesFilter проверяет соответствие задачи фильтрам
func (s *InMemoryStorage) matchesFilter(task *entity.Task, filter *entity.TaskFilter) bool {
	if filter == nil {
		return true
	}

	// Фильтр по статусу
	if filter.Status != nil && task.Status != *filter.Status {
		return false
	}

	// Фильтр по приоритету
	if filter.Priority != nil && task.Priority != *filter.Priority {
		return false
	}

	// Фильтр по тегу
	if filter.Tag != nil {
		found := false
		for _, tag := range task.Tags {
			if tag == *filter.Tag {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// Clear очищает все данные (полезно для тестов)
func (s *InMemoryStorage) Clear() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.tasks = make(map[string]*entity.Task)
}
