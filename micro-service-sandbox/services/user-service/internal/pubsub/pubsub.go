package pubsub

import "context"

type EventType string

const (
	EventTypeUserCreated EventType = "USER_CREATED"
	EventTypeUserUpdated EventType = "USER_UPDATED"
	EventTypeUserDeleted EventType = "USER_DELETED"
)

type UserEvent struct {
	EventType EventType `json:"event_type"`
	UserID    string    `json:"user_id"`
	UserName  string    `json:"user_name"`
	IsActive  bool      `json:"is_active"`
}

// Publisher is the interface for publishing user events
type Publisher interface {
	PublishUserEvent(ctx context.Context, event UserEvent) error
	Close() error
}

// PublisherType represents the type of publisher implementation
type PublisherType string

const (
	PublisherTypeSNS   PublisherType = "sns"
	PublisherTypeKafka PublisherType = "kafka"
)
