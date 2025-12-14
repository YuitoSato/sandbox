package pubsub

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
)

type kafkaUserSubscriber struct {
	reader  *kafka.Reader
	handler UserEventHandler
}

func NewKafkaUserSubscriber(brokers []string, topic string, groupID string, handler UserEventHandler) Subscriber {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})

	return &kafkaUserSubscriber{
		reader:  reader,
		handler: handler,
	}
}

func (s *kafkaUserSubscriber) Start(ctx context.Context) error {
	log.Println("[Kafka-User] Starting subscriber...")

	for {
		select {
		case <-ctx.Done():
			log.Println("[Kafka-User] Subscriber stopped")
			return ctx.Err()
		default:
			msg, err := s.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				log.Printf("[Kafka-User] Failed to read message: %v", err)
				continue
			}

			if err := s.processMessage(ctx, msg.Value); err != nil {
				log.Printf("[Kafka-User] Failed to process message: %v", err)
				continue
			}
		}
	}
}

func (s *kafkaUserSubscriber) processMessage(ctx context.Context, value []byte) error {
	var event UserEvent
	if err := json.Unmarshal(value, &event); err != nil {
		return err
	}

	log.Printf("[Kafka-User] Received event: %s for user: %s", event.EventType, event.UserID)
	return s.handler(ctx, event)
}

func (s *kafkaUserSubscriber) Close() error {
	if s.reader != nil {
		return s.reader.Close()
	}
	return nil
}

// Task Subscriber
type kafkaTaskSubscriber struct {
	reader  *kafka.Reader
	handler TaskEventHandler
}

func NewKafkaTaskSubscriber(brokers []string, topic string, groupID string, handler TaskEventHandler) Subscriber {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})

	return &kafkaTaskSubscriber{
		reader:  reader,
		handler: handler,
	}
}

func (s *kafkaTaskSubscriber) Start(ctx context.Context) error {
	log.Println("[Kafka-Task] Starting subscriber...")

	for {
		select {
		case <-ctx.Done():
			log.Println("[Kafka-Task] Subscriber stopped")
			return ctx.Err()
		default:
			msg, err := s.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				log.Printf("[Kafka-Task] Failed to read message: %v", err)
				continue
			}

			if err := s.processMessage(ctx, msg.Value); err != nil {
				log.Printf("[Kafka-Task] Failed to process message: %v", err)
				continue
			}
		}
	}
}

func (s *kafkaTaskSubscriber) processMessage(ctx context.Context, value []byte) error {
	var event TaskEvent
	if err := json.Unmarshal(value, &event); err != nil {
		return err
	}

	log.Printf("[Kafka-Task] Received event: %s for task: %s", event.EventType, event.TaskID)
	return s.handler(ctx, event)
}

func (s *kafkaTaskSubscriber) Close() error {
	if s.reader != nil {
		return s.reader.Close()
	}
	return nil
}
