package pubsub

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/sns"
)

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

// ParsePublisherType parses a string into PublisherType
func ParsePublisherType(s string) PublisherType {
	switch strings.ToLower(s) {
	case "kafka":
		return PublisherTypeKafka
	default:
		return PublisherTypeSNS
	}
}
