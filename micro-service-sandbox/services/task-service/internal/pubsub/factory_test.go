package pubsub

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockUserEventHandler is a mock implementation of UserEventHandler
func mockUserEventHandler(ctx context.Context, event UserEvent) error {
	return nil
}

func TestNewSubscriber(t *testing.T) {
	tests := []struct {
		name    string
		config  SubscriberConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "successful SQS subscriber creation",
			config: SubscriberConfig{
				Type:        SubscriberTypeSQS,
				Handler:     mockUserEventHandler,
				SQSClient:   &sqs.Client{},
				SQSQueueURL: "https://sqs.us-east-1.amazonaws.com/123456789/test-queue",
			},
			wantErr: false,
		},
		{
			name: "successful Kafka subscriber creation",
			config: SubscriberConfig{
				Type:         SubscriberTypeKafka,
				Handler:      mockUserEventHandler,
				KafkaBrokers: []string{"localhost:9092"},
				KafkaTopic:   "user-events",
			},
			wantErr: false,
		},
		{
			name: "successful Kafka subscriber creation with default group ID",
			config: SubscriberConfig{
				Type:         SubscriberTypeKafka,
				Handler:      mockUserEventHandler,
				KafkaBrokers: []string{"localhost:9092"},
				KafkaTopic:   "user-events",
				KafkaGroupID: "",
			},
			wantErr: false,
		},
		{
			name: "successful Kafka subscriber creation with custom group ID",
			config: SubscriberConfig{
				Type:         SubscriberTypeKafka,
				Handler:      mockUserEventHandler,
				KafkaBrokers: []string{"localhost:9092"},
				KafkaTopic:   "user-events",
				KafkaGroupID: "custom-group",
			},
			wantErr: false,
		},
		{
			name: "error when handler is nil",
			config: SubscriberConfig{
				Type:        SubscriberTypeSQS,
				Handler:     nil,
				SQSClient:   &sqs.Client{},
				SQSQueueURL: "https://sqs.us-east-1.amazonaws.com/123456789/test-queue",
			},
			wantErr: true,
			errMsg:  "event handler is required",
		},
		{
			name: "error when SQS client is nil",
			config: SubscriberConfig{
				Type:        SubscriberTypeSQS,
				Handler:     mockUserEventHandler,
				SQSClient:   nil,
				SQSQueueURL: "https://sqs.us-east-1.amazonaws.com/123456789/test-queue",
			},
			wantErr: true,
			errMsg:  "SQS client is required for SQS subscriber",
		},
		{
			name: "error when SQS queue URL is empty",
			config: SubscriberConfig{
				Type:        SubscriberTypeSQS,
				Handler:     mockUserEventHandler,
				SQSClient:   &sqs.Client{},
				SQSQueueURL: "",
			},
			wantErr: true,
			errMsg:  "SQS queue URL is required for SQS subscriber",
		},
		{
			name: "error when Kafka brokers are empty",
			config: SubscriberConfig{
				Type:         SubscriberTypeKafka,
				Handler:      mockUserEventHandler,
				KafkaBrokers: []string{},
				KafkaTopic:   "user-events",
			},
			wantErr: true,
			errMsg:  "Kafka brokers are required for Kafka subscriber",
		},
		{
			name: "error when Kafka topic is empty",
			config: SubscriberConfig{
				Type:         SubscriberTypeKafka,
				Handler:      mockUserEventHandler,
				KafkaBrokers: []string{"localhost:9092"},
				KafkaTopic:   "",
			},
			wantErr: true,
			errMsg:  "Kafka topic is required for Kafka subscriber",
		},
		{
			name: "error when subscriber type is unknown",
			config: SubscriberConfig{
				Type:    SubscriberType("unknown"),
				Handler: mockUserEventHandler,
			},
			wantErr: true,
			errMsg:  "unknown subscriber type: unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subscriber, err := NewSubscriber(tt.config)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				assert.Nil(t, subscriber)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, subscriber)
			}
		})
	}
}

func TestNewPublisher(t *testing.T) {
	tests := []struct {
		name    string
		config  PublisherConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "successful SNS publisher creation",
			config: PublisherConfig{
				Type:       PublisherTypeSNS,
				SNSClient:  &sns.Client{},
				SNSTopicArn: "arn:aws:sns:us-east-1:123456789:test-topic",
			},
			wantErr: false,
		},
		{
			name: "successful Kafka publisher creation",
			config: PublisherConfig{
				Type:         PublisherTypeKafka,
				KafkaBrokers: []string{"localhost:9092"},
				KafkaTopic:   "task-events",
			},
			wantErr: false,
		},
		{
			name: "error when SNS client is nil",
			config: PublisherConfig{
				Type:       PublisherTypeSNS,
				SNSClient:  nil,
				SNSTopicArn: "arn:aws:sns:us-east-1:123456789:test-topic",
			},
			wantErr: true,
			errMsg:  "SNS client is required for SNS publisher",
		},
		{
			name: "error when SNS topic ARN is empty",
			config: PublisherConfig{
				Type:       PublisherTypeSNS,
				SNSClient:  &sns.Client{},
				SNSTopicArn: "",
			},
			wantErr: true,
			errMsg:  "SNS topic ARN is required for SNS publisher",
		},
		{
			name: "error when Kafka brokers are empty",
			config: PublisherConfig{
				Type:         PublisherTypeKafka,
				KafkaBrokers: []string{},
				KafkaTopic:   "task-events",
			},
			wantErr: true,
			errMsg:  "Kafka brokers are required for Kafka publisher",
		},
		{
			name: "error when Kafka topic is empty",
			config: PublisherConfig{
				Type:         PublisherTypeKafka,
				KafkaBrokers: []string{"localhost:9092"},
				KafkaTopic:   "",
			},
			wantErr: true,
			errMsg:  "Kafka topic is required for Kafka publisher",
		},
		{
			name: "error when publisher type is unknown",
			config: PublisherConfig{
				Type: PublisherType("unknown"),
			},
			wantErr: true,
			errMsg:  "unknown publisher type: unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			publisher, err := NewPublisher(tt.config)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				assert.Nil(t, publisher)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, publisher)
			}
		})
	}
}

func TestParseSubscriberType(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected SubscriberType
	}{
		{
			name:     "parse kafka (lowercase)",
			input:    "kafka",
			expected: SubscriberTypeKafka,
		},
		{
			name:     "parse kafka (uppercase)",
			input:    "KAFKA",
			expected: SubscriberTypeKafka,
		},
		{
			name:     "parse kafka (mixed case)",
			input:    "KaFkA",
			expected: SubscriberTypeKafka,
		},
		{
			name:     "parse sqs (lowercase)",
			input:    "sqs",
			expected: SubscriberTypeSQS,
		},
		{
			name:     "parse sqs (uppercase)",
			input:    "SQS",
			expected: SubscriberTypeSQS,
		},
		{
			name:     "default to sqs for empty string",
			input:    "",
			expected: SubscriberTypeSQS,
		},
		{
			name:     "default to sqs for unknown type",
			input:    "unknown",
			expected: SubscriberTypeSQS,
		},
		{
			name:     "default to sqs for random string",
			input:    "random",
			expected: SubscriberTypeSQS,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParseSubscriberType(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParsePublisherType(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected PublisherType
	}{
		{
			name:     "parse kafka (lowercase)",
			input:    "kafka",
			expected: PublisherTypeKafka,
		},
		{
			name:     "parse kafka (uppercase)",
			input:    "KAFKA",
			expected: PublisherTypeKafka,
		},
		{
			name:     "parse kafka (mixed case)",
			input:    "KaFkA",
			expected: PublisherTypeKafka,
		},
		{
			name:     "default to sns for empty string",
			input:    "",
			expected: PublisherTypeSNS,
		},
		{
			name:     "default to sns for unknown type",
			input:    "unknown",
			expected: PublisherTypeSNS,
		},
		{
			name:     "default to sns for sns (lowercase)",
			input:    "sns",
			expected: PublisherTypeSNS,
		},
		{
			name:     "default to sns for sns (uppercase)",
			input:    "SNS",
			expected: PublisherTypeSNS,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParsePublisherType(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSubscriberIntegration(t *testing.T) {
	t.Run("SQS subscriber can be created and closed", func(t *testing.T) {
		config := SubscriberConfig{
			Type:        SubscriberTypeSQS,
			Handler:     mockUserEventHandler,
			SQSClient:   &sqs.Client{},
			SQSQueueURL: "https://sqs.us-east-1.amazonaws.com/123456789/test-queue",
		}

		subscriber, err := NewSubscriber(config)
		require.NoError(t, err)
		require.NotNil(t, subscriber)

		err = subscriber.Close()
		assert.NoError(t, err)
	})

	t.Run("Kafka subscriber can be created and closed", func(t *testing.T) {
		config := SubscriberConfig{
			Type:         SubscriberTypeKafka,
			Handler:      mockUserEventHandler,
			KafkaBrokers: []string{"localhost:9092"},
			KafkaTopic:   "user-events",
		}

		subscriber, err := NewSubscriber(config)
		require.NoError(t, err)
		require.NotNil(t, subscriber)

		err = subscriber.Close()
		assert.NoError(t, err)
	})
}

func TestPublisherIntegration(t *testing.T) {
	t.Run("SNS publisher can be created and closed", func(t *testing.T) {
		config := PublisherConfig{
			Type:       PublisherTypeSNS,
			SNSClient:  &sns.Client{},
			SNSTopicArn: "arn:aws:sns:us-east-1:123456789:test-topic",
		}

		publisher, err := NewPublisher(config)
		require.NoError(t, err)
		require.NotNil(t, publisher)

		err = publisher.Close()
		assert.NoError(t, err)
	})

	t.Run("Kafka publisher can be created and closed", func(t *testing.T) {
		config := PublisherConfig{
			Type:         PublisherTypeKafka,
			KafkaBrokers: []string{"localhost:9092"},
			KafkaTopic:   "task-events",
		}

		publisher, err := NewPublisher(config)
		require.NoError(t, err)
		require.NotNil(t, publisher)

		err = publisher.Close()
		assert.NoError(t, err)
	})
}

func TestKafkaSubscriberDefaultGroupID(t *testing.T) {
	t.Run("default group ID is set when not provided", func(t *testing.T) {
		config := SubscriberConfig{
			Type:         SubscriberTypeKafka,
			Handler:      mockUserEventHandler,
			KafkaBrokers: []string{"localhost:9092"},
			KafkaTopic:   "user-events",
			KafkaGroupID: "", // Empty group ID
		}

		subscriber, err := NewSubscriber(config)
		require.NoError(t, err)
		require.NotNil(t, subscriber)

		// Verify it's a Kafka subscriber
		_, ok := subscriber.(*kafkaSubscriber)
		assert.True(t, ok, "subscriber should be a kafkaSubscriber")

		err = subscriber.Close()
		assert.NoError(t, err)
	})
}

// Test helper to verify subscriber implements Subscriber interface
func TestSubscriberInterface(t *testing.T) {
	t.Run("SQS subscriber implements Subscriber interface", func(t *testing.T) {
		config := SubscriberConfig{
			Type:        SubscriberTypeSQS,
			Handler:     mockUserEventHandler,
			SQSClient:   &sqs.Client{},
			SQSQueueURL: "https://sqs.us-east-1.amazonaws.com/123456789/test-queue",
		}

		subscriber, err := NewSubscriber(config)
		require.NoError(t, err)

		var _ Subscriber = subscriber
	})

	t.Run("Kafka subscriber implements Subscriber interface", func(t *testing.T) {
		config := SubscriberConfig{
			Type:         SubscriberTypeKafka,
			Handler:      mockUserEventHandler,
			KafkaBrokers: []string{"localhost:9092"},
			KafkaTopic:   "user-events",
		}

		subscriber, err := NewSubscriber(config)
		require.NoError(t, err)

		var _ Subscriber = subscriber
	})
}

// Test helper to verify publisher implements Publisher interface
func TestPublisherInterface(t *testing.T) {
	t.Run("SNS publisher implements Publisher interface", func(t *testing.T) {
		config := PublisherConfig{
			Type:       PublisherTypeSNS,
			SNSClient:  &sns.Client{},
			SNSTopicArn: "arn:aws:sns:us-east-1:123456789:test-topic",
		}

		publisher, err := NewPublisher(config)
		require.NoError(t, err)

		var _ Publisher = publisher
	})

	t.Run("Kafka publisher implements Publisher interface", func(t *testing.T) {
		config := PublisherConfig{
			Type:         PublisherTypeKafka,
			KafkaBrokers: []string{"localhost:9092"},
			KafkaTopic:   "task-events",
		}

		publisher, err := NewPublisher(config)
		require.NoError(t, err)

		var _ Publisher = publisher
	})
}

// Test error handler
func TestSubscriberWithErrorHandler(t *testing.T) {
	errorHandler := func(ctx context.Context, event UserEvent) error {
		return errors.New("handler error")
	}

	t.Run("SQS subscriber with error handler", func(t *testing.T) {
		config := SubscriberConfig{
			Type:        SubscriberTypeSQS,
			Handler:     errorHandler,
			SQSClient:   &sqs.Client{},
			SQSQueueURL: "https://sqs.us-east-1.amazonaws.com/123456789/test-queue",
		}

		subscriber, err := NewSubscriber(config)
		require.NoError(t, err)
		assert.NotNil(t, subscriber)
	})

	t.Run("Kafka subscriber with error handler", func(t *testing.T) {
		config := SubscriberConfig{
			Type:         SubscriberTypeKafka,
			Handler:      errorHandler,
			KafkaBrokers: []string{"localhost:9092"},
			KafkaTopic:   "user-events",
		}

		subscriber, err := NewSubscriber(config)
		require.NoError(t, err)
		assert.NotNil(t, subscriber)
	})
}

