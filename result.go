package taskiq

import (
	"context"
)

// ResultBackend is an interface for storing and retrieving task results.
type ResultBackend interface {
	// SetResult
	SetResult(ctx context.Context, taskID string, result *TaskResult) error
	// GetResult
	GetResult(ctx context.Context, taskID string) (*TaskResult, error)
	// IsReady
	IsReady(ctx context.Context, taskID string) (bool, error)

	// // WaitResult
	// WaitResult(ctx context.Context, taskID string) (*TaskResult, error)
	// // WaitResultWithTimeout
	// WaitResultWithTimeout(ctx context.Context, taskID string, timeout time.Duration) (*TaskResult, error)
}

type ResultBackendExtend interface {
	SetTaskProgress(taskID string, progress any) error
	GetTaskProgress(taskID string) (any, error)
}

type TaskStatus int

const (
	TaskStatusPending TaskStatus = iota
	TaskStatusRunning
	TaskStatusCompleted
	TaskStatusFailed
)

type TaskResult struct {
	Status        TaskStatus `json:"status"`
	ReturnValue   any        `json:"return_value"`
	IsError       bool       `json:"is_error"`
	ErrorMessage  string     `json:"error_message,omitempty"`
	ExecutionTime float64    `json:"execution_time"`
	Logs          string     `json:"logs,omitempty"`
}

func NewResult(returnValue any, executionTime float64) *TaskResult {
	return &TaskResult{
		ReturnValue:   returnValue,
		IsError:       false,
		ExecutionTime: executionTime,
		Logs:          "",
	}
}

func NewErrorResult(err error, executionTime float64) *TaskResult {
	return &TaskResult{
		ReturnValue:   nil,
		IsError:       true,
		ErrorMessage:  err.Error(),
		ExecutionTime: executionTime,
		Logs:          "",
	}
}
