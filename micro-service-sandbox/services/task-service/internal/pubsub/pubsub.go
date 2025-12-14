package pubsub

import "context"

// User Events (for subscribing)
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

// Task Events (for publishing)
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

// UserEventHandler is a function that handles user events
type UserEventHandler func(ctx context.Context, event UserEvent) error

// Subscriber is the interface for subscribing to user events
type Subscriber interface {
	Start(ctx context.Context) error
	Close() error
}

// Publisher is the interface for publishing task events
type Publisher interface {
	PublishTaskEvent(ctx context.Context, event TaskEvent) error
	Close() error
}

// SubscriberType represents the type of subscriber implementation
type SubscriberType string

// PublisherType represents the type of publisher implementation
type PublisherType string

const (
	SubscriberTypeSQS   SubscriberType = "sqs"
	SubscriberTypeKafka SubscriberType = "kafka"
	PublisherTypeSNS    PublisherType  = "sns"
	PublisherTypeKafka  PublisherType  = "kafka"
)
