package taskiq

import (
	"context"
	"time"
)

// TaskIDGenerator 定义生成任务ID的函数类型
type TaskIDGenerator func() string

// TaskHandler 定义处理任务的函数类型
type TaskHandler func(ctx context.Context, args []any, kwargs map[string]any) (any, error)

type TaskLabel struct {
	Key   string
	Value string
}

type Task struct {
	ID     string
	Name   string
	Status TaskStatus
	Res    ResultBackend
	RType  string

	Handler TaskHandler
}

type TaskMeta struct {
	CrtRetryNum      int
	MaxRetryNum      int
	MaxRetryInterval int
	Payload          any
	Priority         int64
	OrderTime        int64

	log string
	err string

	CreateTime time.Duration
	// UpdateTime time.Duration
}
