package taskiq

import (
	"context"
	"maps"
	"sync"

	"github.com/google/uuid"
)

type Broker interface {
	// Startup 启动Broker时执行
	Startup(ctx context.Context) error
	// Shutdonw 关闭Broker时执行
	Shutdonw(ctx context.Context) error

	// Kick 发送消息到外部队列(例如Redis、RabbitMQ...)
	Kick(ctx context.Context, msg *Message) error
	// Listen 从消息队列中获取消息
	Listen(ctx context.Context) (*BrokerMessage, error)

	// RegisterTask 将任务注册到任务列表中
	RegisterTask(taskName string, handler TaskHandler) error

	// GetTask 根据任务名查找任务
	GetTask(taskName string) (*Task, error)
	// GetAllTasks 返回所有已注册的任务列表
	GetAllTasks() map[string]*Task

	// 	// middleware
	// 	WithMiddlewares(mws ...Middleware)

	// // hooks
	// WithHook(when string, fn any)

	// WithIDGenerator 设置ID生成器
	WithIDGenerator(idGenerator TaskIDGenerator)

	// WithSerializer 设置序列化器
	WithSerializer(serializer Serializer)
}

type AsyncBroker struct {
	IDGen        TaskIDGenerator
	TaskRegistry map[string]*Task
	Middlewares  []Middleware
	ResultBD     ResultBackend
	Serializer   Serializer

	mu sync.Mutex
}

func NewAsyncBroker(rd ResultBackend, ser Serializer) *AsyncBroker {
	return &AsyncBroker{
		IDGen:        DefaultTaskIDGenerator,
		TaskRegistry: make(map[string]*Task),
		ResultBD:     rd,
		Serializer:   ser,
		mu:           sync.Mutex{},
	}
}

func (ab *AsyncBroker) RegisterTask(taskName string, handler TaskHandler) error {
	ab.mu.Lock()
	defer ab.mu.Unlock()
	if _, ok := ab.TaskRegistry[taskName]; ok {
		return ErrTaskAlreadyRegistered
	}

	ab.TaskRegistry[taskName] = &Task{
		ID:      ab.IDGen(),
		Name:    taskName,
		Status:  TaskStatusPending,
		Res:     ab.ResultBD,
		RType:   "",
		Handler: handler,
	}
	return nil
}

func (ab *AsyncBroker) GetTask(taskName string) (*Task, error) {
	ab.mu.Lock()
	defer ab.mu.Unlock()
	if task, ok := ab.TaskRegistry[taskName]; ok {
		return task, nil
	}
	return nil, ErrTaskNotFound
}

func (ab *AsyncBroker) GetAllTasks() map[string]*Task {
	ab.mu.Lock()
	defer ab.mu.Unlock()
	tasks := make(map[string]*Task, len(ab.TaskRegistry))
	maps.Copy(tasks, ab.TaskRegistry)
	return tasks
}

// WithIDGenerator implements taskiq.Broker.
func (ab *AsyncBroker) WithIDGenerator(idGenerator TaskIDGenerator) {
	ab.IDGen = idGenerator
}

// WithSerializer implements taskiq.Broker.
func (ab *AsyncBroker) WithSerializer(serializer Serializer) {
	ab.Serializer = serializer
}

func DefaultTaskIDGenerator() string {
	return uuid.New().String()
}
