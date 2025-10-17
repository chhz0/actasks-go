package taskiq

import "context"

type contextKey string

const (
	brokerKey   contextKey = "Broker"
	taskMetaKey contextKey = "TaskMeta"
)

// WithTaskMeta 返回一个携带taskMeta的context
func WithTaskMeta(ctx context.Context, tm *TaskMeta) context.Context {
	return context.WithValue(ctx, taskMetaKey, tm)
}

// TaskMetaFromCtx 从context中获取到taskMeta
func TaskMetaFromCtx(ctx context.Context) (*TaskMeta, bool) {
	tm, ok := ctx.Value(taskMetaKey).(*TaskMeta)
	return tm, ok
}
