package pubsub

import (
	"context"
	"encoding/json"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"
)

type snsPublisher struct {
	client   *sns.Client
	topicArn string
}

// NewSNSPublisher creates a new SNS-based publisher
func NewSNSPublisher(client *sns.Client, topicArn string) Publisher {
	return &snsPublisher{
		client:   client,
		topicArn: topicArn,
	}
}

func (p *snsPublisher) PublishUserEvent(ctx context.Context, event UserEvent) error {
	message, err := json.Marshal(event)
	if err != nil {
		return err
	}

	input := &sns.PublishInput{
		TopicArn: aws.String(p.topicArn),
		Message:  aws.String(string(message)),
	}

	_, err = p.client.Publish(ctx, input)
	if err != nil {
		log.Printf("[SNS] Failed to publish event: %v", err)
		return err
	}

	log.Printf("[SNS] Published event: %s for user: %s", event.EventType, event.UserID)
	return nil
}

func (p *snsPublisher) Close() error {
	// SNS client doesn't need explicit closing
	return nil
}
