package taskiq

import "time"

type Message struct {
	TaskID   string         `json:"task_id"`
	TaskName string         `json:"task_name"`
	Args     []any          `json:"args"`
	KwArgs   map[string]any `json:"kwargs"`
	Labels   []TaskLabel    `json:"labels"`
	SendTime time.Time      `json:"send_time"`
}

func NewMessage(taskID, taskName string) *Message {
	return &Message{
		TaskID:   taskID,
		TaskName: taskName,
		Args:     []any{},
		KwArgs:   map[string]any{},
		Labels:   []TaskLabel{},
		SendTime: time.Now(),
	}
}

func (m *Message) WithArgs(args ...any) *Message {
	m.Args = args
	return m
}

func (m *Message) WithKwArgs(kwArgs map[string]any) *Message {
	m.KwArgs = kwArgs
	return m
}

func (m *Message) WithLabels(labels ...TaskLabel) *Message {
	m.Labels = labels
	return m
}

type BrokerMessage struct {
	*Message
}
