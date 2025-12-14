package pubsub

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

type SNSMessage struct {
	Message string `json:"Message"`
}

type sqsUserSubscriber struct {
	client   *sqs.Client
	queueURL string
	handler  UserEventHandler
}

func NewSQSUserSubscriber(client *sqs.Client, queueURL string, handler UserEventHandler) Subscriber {
	return &sqsUserSubscriber{
		client:   client,
		queueURL: queueURL,
		handler:  handler,
	}
}

func (s *sqsUserSubscriber) Start(ctx context.Context) error {
	log.Println("[SQS-User] Starting subscriber...")

	for {
		select {
		case <-ctx.Done():
			log.Println("[SQS-User] Subscriber stopped")
			return ctx.Err()
		default:
			if err := s.pollMessages(ctx); err != nil {
				log.Printf("[SQS-User] Poll error: %v", err)
			}
		}
	}
}

func (s *sqsUserSubscriber) pollMessages(ctx context.Context) error {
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
			log.Printf("[SQS-User] Failed to process message: %v", err)
			continue
		}

		_, err := s.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
			QueueUrl:      aws.String(s.queueURL),
			ReceiptHandle: msg.ReceiptHandle,
		})
		if err != nil {
			log.Printf("[SQS-User] Failed to delete message: %v", err)
		}
	}

	return nil
}

func (s *sqsUserSubscriber) processMessage(ctx context.Context, body string) error {
	var snsMsg SNSMessage
	if err := json.Unmarshal([]byte(body), &snsMsg); err != nil {
		return s.handleEvent(ctx, body)
	}

	if snsMsg.Message != "" {
		return s.handleEvent(ctx, snsMsg.Message)
	}

	return s.handleEvent(ctx, body)
}

func (s *sqsUserSubscriber) handleEvent(ctx context.Context, message string) error {
	var event UserEvent
	if err := json.Unmarshal([]byte(message), &event); err != nil {
		return err
	}

	log.Printf("[SQS-User] Received event: %s for user: %s", event.EventType, event.UserID)
	return s.handler(ctx, event)
}

func (s *sqsUserSubscriber) Close() error {
	return nil
}

// Task Subscriber
type sqsTaskSubscriber struct {
	client   *sqs.Client
	queueURL string
	handler  TaskEventHandler
}

func NewSQSTaskSubscriber(client *sqs.Client, queueURL string, handler TaskEventHandler) Subscriber {
	return &sqsTaskSubscriber{
		client:   client,
		queueURL: queueURL,
		handler:  handler,
	}
}

func (s *sqsTaskSubscriber) Start(ctx context.Context) error {
	log.Println("[SQS-Task] Starting subscriber...")

	for {
		select {
		case <-ctx.Done():
			log.Println("[SQS-Task] Subscriber stopped")
			return ctx.Err()
		default:
			if err := s.pollMessages(ctx); err != nil {
				log.Printf("[SQS-Task] Poll error: %v", err)
			}
		}
	}
}

func (s *sqsTaskSubscriber) pollMessages(ctx context.Context) error {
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
			log.Printf("[SQS-Task] Failed to process message: %v", err)
			continue
		}

		_, err := s.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
			QueueUrl:      aws.String(s.queueURL),
			ReceiptHandle: msg.ReceiptHandle,
		})
		if err != nil {
			log.Printf("[SQS-Task] Failed to delete message: %v", err)
		}
	}

	return nil
}

func (s *sqsTaskSubscriber) processMessage(ctx context.Context, body string) error {
	var snsMsg SNSMessage
	if err := json.Unmarshal([]byte(body), &snsMsg); err != nil {
		return s.handleEvent(ctx, body)
	}

	if snsMsg.Message != "" {
		return s.handleEvent(ctx, snsMsg.Message)
	}

	return s.handleEvent(ctx, body)
}

func (s *sqsTaskSubscriber) handleEvent(ctx context.Context, message string) error {
	var event TaskEvent
	if err := json.Unmarshal([]byte(message), &event); err != nil {
		return err
	}

	log.Printf("[SQS-Task] Received event: %s for task: %s", event.EventType, event.TaskID)
	return s.handler(ctx, event)
}

func (s *sqsTaskSubscriber) Close() error {
	return nil
}
