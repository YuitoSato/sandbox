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

func (p *snsPublisher) PublishTaskEvent(ctx context.Context, event TaskEvent) error {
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
		log.Printf("[SNS] Failed to publish task event: %v", err)
		return err
	}

	log.Printf("[SNS] Published task event: %s for task: %s", event.EventType, event.TaskID)
	return nil
}

func (p *snsPublisher) Close() error {
	return nil
}
