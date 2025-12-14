package pubsub

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// SNSMessage represents the wrapper structure when messages come from SNS
type SNSMessage struct {
	Message string `json:"Message"`
}

type sqsSubscriber struct {
	client   *sqs.Client
	queueURL string
	handler  UserEventHandler
}

// NewSQSSubscriber creates a new SQS-based subscriber
func NewSQSSubscriber(client *sqs.Client, queueURL string, handler UserEventHandler) Subscriber {
	return &sqsSubscriber{
		client:   client,
		queueURL: queueURL,
		handler:  handler,
	}
}

func (s *sqsSubscriber) Start(ctx context.Context) error {
	log.Println("[SQS] Starting subscriber...")

	for {
		select {
		case <-ctx.Done():
			log.Println("[SQS] Subscriber stopped")
			return ctx.Err()
		default:
			if err := s.pollMessages(ctx); err != nil {
				log.Printf("[SQS] Poll error: %v", err)
			}
		}
	}
}

func (s *sqsSubscriber) pollMessages(ctx context.Context) error {
	result, err := s.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(s.queueURL),
		MaxNumberOfMessages: 10,
		WaitTimeSeconds:     20,
	})
	if err != nil {
		time.Sleep(5 * time.Second)
		return err
	}

	for _, msg := range result.Messages {
		if err := s.processMessage(ctx, *msg.Body); err != nil {
			log.Printf("[SQS] Failed to process message: %v", err)
			continue
		}

		// Delete message after successful processing
		_, err := s.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
			QueueUrl:      aws.String(s.queueURL),
			ReceiptHandle: msg.ReceiptHandle,
		})
		if err != nil {
			log.Printf("[SQS] Failed to delete message: %v", err)
		}
	}

	return nil
}

func (s *sqsSubscriber) processMessage(ctx context.Context, body string) error {
	// SNS wraps the message in another JSON structure
	var snsMsg SNSMessage
	if err := json.Unmarshal([]byte(body), &snsMsg); err != nil {
		// Try direct parse if not SNS wrapped
		return s.handleEvent(ctx, body)
	}

	if snsMsg.Message != "" {
		return s.handleEvent(ctx, snsMsg.Message)
	}

	return s.handleEvent(ctx, body)
}

func (s *sqsSubscriber) handleEvent(ctx context.Context, message string) error {
	var event UserEvent
	if err := json.Unmarshal([]byte(message), &event); err != nil {
		return err
	}

	log.Printf("[SQS] Received event: %s for user: %s", event.EventType, event.UserID)
	return s.handler(ctx, event)
}

func (s *sqsSubscriber) Close() error {
	// SQS client doesn't need explicit closing
	return nil
}
