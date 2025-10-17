package taskiq

import "context"

// Middleware 定义中间件接口
type Middleware interface {
	PreSend(ctx context.Context, msg *Message) error
	PostSend(ctx context.Context, msg *Message) error
	PreExecute(ctx context.Context) error
	PostExecute(ctx context.Context) error
	OnError(ctx context.Context, err error)
}
