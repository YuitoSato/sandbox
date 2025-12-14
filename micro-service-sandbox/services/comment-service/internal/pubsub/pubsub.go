package pubsub

import "context"

// User Events
type UserEventType string

const (
	UserEventTypeCreated UserEventType = "USER_CREATED"
	UserEventTypeUpdated UserEventType = "USER_UPDATED"
	UserEventTypeDeleted UserEventType = "USER_DELETED"
)

type UserEvent struct {
	EventType UserEventType `json:"event_type"`
	UserID    string        `json:"user_id"`
	UserName  string        `json:"user_name"`
	IsActive  bool          `json:"is_active"`
}

// Task Events
type TaskEventType string

const (
	TaskEventTypeCreated TaskEventType = "TASK_CREATED"
	TaskEventTypeUpdated TaskEventType = "TASK_UPDATED"
	TaskEventTypeDeleted TaskEventType = "TASK_DELETED"
)

type TaskEvent struct {
	EventType TaskEventType `json:"event_type"`
	TaskID    string        `json:"task_id"`
	TaskName  string        `json:"task_name"`
}

// Handlers
type UserEventHandler func(ctx context.Context, event UserEvent) error
type TaskEventHandler func(ctx context.Context, event TaskEvent) error

// Subscriber interface
type Subscriber interface {
	Start(ctx context.Context) error
	Close() error
}

// SubscriberType
type SubscriberType string

const (
	SubscriberTypeSQS   SubscriberType = "sqs"
	SubscriberTypeKafka SubscriberType = "kafka"
)
