package entity

import "errors"

var (
	// Task related errors
	ErrTaskNotFound            = errors.New("task not found")
	ErrTaskTitleRequired       = errors.New("task title is required")
	ErrTaskDescriptionRequired = errors.New("task description is required")
	ErrInvalidTaskStatus       = errors.New("invalid task status")
	ErrInvalidTaskPriority     = errors.New("invalid task priority")
	ErrTaskIDRequired          = errors.New("task ID is required")

	// General errors
	ErrInvalidRequest = errors.New("invalid request")
	ErrInternalServer = errors.New("internal server error")
)
