package pubsub

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
)

type kafkaSubscriber struct {
	reader  *kafka.Reader
	handler UserEventHandler
}

// NewKafkaSubscriber creates a new Kafka-based subscriber
func NewKafkaSubscriber(brokers []string, topic string, groupID string, handler UserEventHandler) Subscriber {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	return &kafkaSubscriber{
		reader:  reader,
		handler: handler,
	}
}

func (s *kafkaSubscriber) Start(ctx context.Context) error {
	log.Println("[Kafka] Starting subscriber...")

	for {
		select {
		case <-ctx.Done():
			log.Println("[Kafka] Subscriber stopped")
			return ctx.Err()
		default:
			msg, err := s.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				log.Printf("[Kafka] Failed to read message: %v", err)
				continue
			}

			if err := s.processMessage(ctx, msg.Value); err != nil {
				log.Printf("[Kafka] Failed to process message: %v", err)
				continue
			}
		}
	}
}

func (s *kafkaSubscriber) processMessage(ctx context.Context, value []byte) error {
	var event UserEvent
	if err := json.Unmarshal(value, &event); err != nil {
		return err
	}

	log.Printf("[Kafka] Received event: %s for user: %s", event.EventType, event.UserID)
	return s.handler(ctx, event)
}

func (s *kafkaSubscriber) Close() error {
	if s.reader != nil {
		return s.reader.Close()
	}
	return nil
}
