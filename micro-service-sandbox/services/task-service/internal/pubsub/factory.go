package pubsub

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// SubscriberConfig holds configuration for creating a subscriber
type SubscriberConfig struct {
	Type    SubscriberType
	Handler UserEventHandler

	// SQS configuration
	SQSClient   *sqs.Client
	SQSQueueURL string

	// Kafka configuration
	KafkaBrokers []string
	KafkaTopic   string
	KafkaGroupID string
}

// NewSubscriber creates a subscriber based on the configuration
func NewSubscriber(config SubscriberConfig) (Subscriber, error) {
	if config.Handler == nil {
		return nil, fmt.Errorf("event handler is required")
	}

	switch config.Type {
	case SubscriberTypeSQS:
		if config.SQSClient == nil {
			return nil, fmt.Errorf("SQS client is required for SQS subscriber")
		}
		if config.SQSQueueURL == "" {
			return nil, fmt.Errorf("SQS queue URL is required for SQS subscriber")
		}
		return NewSQSSubscriber(config.SQSClient, config.SQSQueueURL, config.Handler), nil

	case SubscriberTypeKafka:
		if len(config.KafkaBrokers) == 0 {
			return nil, fmt.Errorf("Kafka brokers are required for Kafka subscriber")
		}
		if config.KafkaTopic == "" {
			return nil, fmt.Errorf("Kafka topic is required for Kafka subscriber")
		}
		groupID := config.KafkaGroupID
		if groupID == "" {
			groupID = "task-service-group"
		}
		return NewKafkaSubscriber(config.KafkaBrokers, config.KafkaTopic, groupID, config.Handler), nil

	default:
		return nil, fmt.Errorf("unknown subscriber type: %s", config.Type)
	}
}

// PublisherConfig holds configuration for creating a publisher
type PublisherConfig struct {
	Type PublisherType

	// SNS configuration
	SNSClient   *sns.Client
	SNSTopicArn string

	// Kafka configuration
	KafkaBrokers []string
	KafkaTopic   string
}

// NewPublisher creates a publisher based on the configuration
func NewPublisher(config PublisherConfig) (Publisher, error) {
	switch config.Type {
	case PublisherTypeSNS:
		if config.SNSClient == nil {
			return nil, fmt.Errorf("SNS client is required for SNS publisher")
		}
		if config.SNSTopicArn == "" {
			return nil, fmt.Errorf("SNS topic ARN is required for SNS publisher")
		}
		return NewSNSPublisher(config.SNSClient, config.SNSTopicArn), nil

	case PublisherTypeKafka:
		if len(config.KafkaBrokers) == 0 {
			return nil, fmt.Errorf("Kafka brokers are required for Kafka publisher")
		}
		if config.KafkaTopic == "" {
			return nil, fmt.Errorf("Kafka topic is required for Kafka publisher")
		}
		return NewKafkaPublisher(config.KafkaBrokers, config.KafkaTopic), nil

	default:
		return nil, fmt.Errorf("unknown publisher type: %s", config.Type)
	}
}

// ParseSubscriberType parses a string into SubscriberType
func ParseSubscriberType(s string) SubscriberType {
	switch strings.ToLower(s) {
	case "kafka":
		return SubscriberTypeKafka
	default:
		return SubscriberTypeSQS
	}
}

// ParsePublisherType parses a string into PublisherType
func ParsePublisherType(s string) PublisherType {
	switch strings.ToLower(s) {
	case "kafka":
		return PublisherTypeKafka
	default:
		return PublisherTypeSNS
	}
}
