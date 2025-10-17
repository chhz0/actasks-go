package broker

import (
	"context"
	"sync"

	"github.com/dangpangch/taskiq-go"
	"github.com/dangpangch/taskiq-go/serializer"
)

type InMemoryResult struct {
	MaxStoredResults int
	Results          map[string]*taskiq.TaskResult

	mu sync.RWMutex
}

func NewInMemoryResult(maxStoredResults int) *InMemoryResult {
	return &InMemoryResult{
		MaxStoredResults: maxStoredResults,
		Results:          make(map[string]*taskiq.TaskResult),
	}
}

// GetResult implements taskiq.ResultBackend.
func (r *InMemoryResult) GetResult(ctx context.Context, taskID string) (*taskiq.TaskResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result, ok := r.Results[taskID]
	if !ok {
		return nil, taskiq.ErrResultNotFound
	}
	return result, nil
}

// IsReady implements taskiq.ResultBackend.
func (r *InMemoryResult) IsReady(ctx context.Context, taskID string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result, ok := r.Results[taskID]
	if !ok {
		return false, taskiq.ErrResultNotFound
	}
	return result.Status == taskiq.TaskStatusCompleted, nil
}

// SetResult implements taskiq.ResultBackend.
func (r *InMemoryResult) SetResult(ctx context.Context, taskID string, result *taskiq.TaskResult) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.Results) >= r.MaxStoredResults {
		return taskiq.ErrMaxResultsReached
	}
	r.Results[taskID] = result
	return nil
}

var _ taskiq.ResultBackend = (*InMemoryResult)(nil)

type InMemoryBroker struct {
	*taskiq.AsyncBroker

	running  bool
	msgQueue chan *taskiq.Message
	stop     chan struct{}
	rw       sync.RWMutex
}

func NewInMemoryBroker() *InMemoryBroker {
	return &InMemoryBroker{
		AsyncBroker: taskiq.NewAsyncBroker(
			NewInMemoryResult(maxStoredResults),
			serializer.NewJSONSerializer(),
		),
	}
}

// Kick implements taskiq.Broker.
func (b *InMemoryBroker) Kick(ctx context.Context, msg *taskiq.Message) error {
	// todo exec middleware.preSend

	// todo validate message

	select {
	case b.msgQueue <- msg:
		// todo exec middleware.postSend
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Listen implements taskiq.Broker.
func (b *InMemoryBroker) Listen(ctx context.Context) (*taskiq.BrokerMessage, error) {
	b.rw.Lock()
	if b.running {
		b.rw.Unlock()
		return nil, taskiq.ErrBrokerAlreadyRunning
	}
	b.running = true
	b.rw.Unlock()

	out := make(chan *taskiq.BrokerMessage)

	go func() {
		for {
			select {
			case msg := <-b.msgQueue:
				select {
				case out <- &taskiq.BrokerMessage{
					Message: msg,
				}:
				case <-ctx.Done():
					return
				case <-b.stop:
					return
				}
			case <-ctx.Done():
				return
			case <-b.stop:
				return
			}
		}
	}()

	return <-out, nil
}

// Startup implements taskiq.Broker.
func (b *InMemoryBroker) Startup(ctx context.Context) error {
	return nil
}

// Shutdonw implements taskiq.Broker.
func (b *InMemoryBroker) Shutdonw(ctx context.Context) error {
	b.rw.Lock()
	defer b.rw.Unlock()

	if b.running {
		close(b.stop)
		b.running = false
	}

	return nil
}



var _ taskiq.Broker = (*InMemoryBroker)(nil)
