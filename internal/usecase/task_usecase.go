package usecase

import (
	"crypto/md5"
	"fmt"
	"time"

	"LiveOnceTestTask/internal/entity"
	"LiveOnceTestTask/internal/infrastructure/logger"
	"LiveOnceTestTask/internal/repository"
)

// taskUseCase реализация TaskUseCase
type taskUseCase struct {
	taskRepo repository.TaskRepository
	logger   *logger.AsyncLogger
}

// NewTaskUseCase создает новый use case для задач
func NewTaskUseCase(taskRepo repository.TaskRepository, logger *logger.AsyncLogger) TaskUseCase {
	return &taskUseCase{
		taskRepo: taskRepo,
		logger:   logger,
	}
}

// CreateTask создает новую задачу
func (u *taskUseCase) CreateTask(req *entity.CreateTaskRequest) (*entity.Task, error) {
	// Валидируем запрос
	if err := req.Validate(); err != nil {
		u.logger.ErrorWithContext("Failed to validate create task request", map[string]interface{}{
			"error":       err.Error(),
			"title":       req.Title,
			"description": req.Description,
			"status":      req.Status,
		})
		return nil, err
	}

	// Создаем задачу
	now := time.Now()
	task := &entity.Task{
		ID:          u.generateID(req.Title, now),
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Priority:    req.Priority,
		CreatedAt:   now,
		UpdatedAt:   now,
		DueDate:     req.DueDate,
		Tags:        req.Tags,
	}

	// Сохраняем в репозитории
	if err := u.taskRepo.Create(task); err != nil {
		u.logger.ErrorWithContext("Failed to create task", map[string]interface{}{
			"error":   err.Error(),
			"task_id": task.ID,
			"title":   task.Title,
		})
		return nil, err
	}

	// Логируем успешное создание
	u.logger.LogTaskAction("created", task.ID, map[string]interface{}{
		"title":        task.Title,
		"status":       task.Status,
		"priority":     task.Priority,
		"tags_count":   len(task.Tags),
		"has_due_date": task.DueDate != nil,
	})

	return task, nil
}

// GetTask возвращает задачу по ID
func (u *taskUseCase) GetTask(id string) (*entity.Task, error) {
	if id == "" {
		u.logger.Error("Get task called with empty ID")
		return nil, entity.ErrTaskIDRequired
	}

	task, err := u.taskRepo.GetByID(id)
	if err != nil {
		if err == entity.ErrTaskNotFound {
			u.logger.InfoWithContext("Task not found", map[string]interface{}{
				"task_id": id,
			})
		} else {
			u.logger.ErrorWithContext("Failed to get task", map[string]interface{}{
				"error":   err.Error(),
				"task_id": id,
			})
		}
		return nil, err
	}

	// Логируем успешное получение
	u.logger.LogTaskAction("retrieved", task.ID, map[string]interface{}{
		"title":  task.Title,
		"status": task.Status,
	})

	return task, nil
}

// ListTasks возвращает список задач с фильтрацией
func (u *taskUseCase) ListTasks(filter *entity.TaskFilter) ([]*entity.Task, error) {
	tasks, err := u.taskRepo.GetAll(filter)
	if err != nil {
		u.logger.ErrorWithContext("Failed to list tasks", map[string]interface{}{
			"error": err.Error(),
		})
		return nil, err
	}

	// Подготавливаем контекст для логирования
	logContext := map[string]interface{}{
		"tasks_count": len(tasks),
	}

	if filter != nil {
		if filter.Status != nil {
			logContext["filter_status"] = *filter.Status
		}
		if filter.Priority != nil {
			logContext["filter_priority"] = *filter.Priority
		}
		if filter.Tag != nil {
			logContext["filter_tag"] = *filter.Tag
		}
	}

	// Логируем успешное получение списка
	u.logger.InfoWithContext("Tasks list retrieved", logContext)

	return tasks, nil
}

// GetStatuses возвращает список доступных статусов
func (u *taskUseCase) GetStatuses() []entity.TaskStatus {
	u.logger.Info("Retrieved available statuses")
	return entity.ValidStatuses
}

// GetPriorities возвращает список доступных приоритетов
func (u *taskUseCase) GetPriorities() []entity.Priority {
	u.logger.Info("Retrieved available priorities")
	return entity.ValidPriorities
}

// generateID генерирует уникальный ID для задачи
func (u *taskUseCase) generateID(title string, timestamp time.Time) string {
	data := fmt.Sprintf("%s-%d", title, timestamp.UnixNano())
	hash := md5.Sum([]byte(data))
	return fmt.Sprintf("%x", hash)
}
