package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/micro-service-sandbox/services/task-service/internal/handler"
	"github.com/micro-service-sandbox/services/task-service/internal/model"
	"github.com/micro-service-sandbox/services/task-service/internal/pubsub"
	"github.com/micro-service-sandbox/services/task-service/internal/repository"
	"github.com/micro-service-sandbox/services/task-service/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Database connection
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "taskdb")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(&model.Task{}, &model.User{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Repositories
	taskRepo := repository.NewTaskRepository(db)
	userRepo := repository.NewUserRepository(db)

	// Create event handler for user events
	userEventHandler := createUserEventHandler(userRepo)

	// Start subscriber for user events
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	subscriber, err := createSubscriber(userEventHandler)
	if err != nil {
		log.Fatalf("Failed to create subscriber: %v", err)
	}

	go func() {
		if err := subscriber.Start(ctx); err != nil && err != context.Canceled {
			log.Printf("Subscriber error: %v", err)
		}
	}()

	// Create publisher for task events
	publisher, err := createPublisher()
	if err != nil {
		log.Fatalf("Failed to create publisher: %v", err)
	}
	defer publisher.Close()

	// gRPC handler
	taskHandler := handler.NewTaskHandler(taskRepo, userRepo, publisher)

	// gRPC server
	grpcPort := getEnv("GRPC_PORT", "50052")
	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	server := grpc.NewServer()
	pb.RegisterTaskServiceServer(server, taskHandler)
	reflection.Register(server)

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down...")
		cancel()
		subscriber.Close()
		publisher.Close()
		server.GracefulStop()
	}()

	log.Printf("Task service starting on port %s", grpcPort)
	if err := server.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func createUserEventHandler(userRepo repository.UserRepository) pubsub.UserEventHandler {
	return func(ctx context.Context, event pubsub.UserEvent) error {
		switch event.EventType {
		case pubsub.UserEventTypeCreated, pubsub.UserEventTypeUpdated:
			user := &model.User{
				ID:       event.UserID,
				Name:     event.UserName,
				IsActive: event.IsActive,
			}
			if err := userRepo.Upsert(ctx, user); err != nil {
				return err
			}
			log.Printf("User synced: %s (%s, active=%v)", user.ID, user.Name, user.IsActive)

		case pubsub.UserEventTypeDeleted:
			if err := userRepo.Delete(ctx, event.UserID); err != nil {
				return err
			}
			log.Printf("User deleted: %s", event.UserID)
		}
		return nil
	}
}

func createSubscriber(handler pubsub.UserEventHandler) (pubsub.Subscriber, error) {
	pubsubType := pubsub.ParseSubscriberType(getEnv("PUBSUB_TYPE", "sqs"))
	log.Printf("Using subscriber type: %s", pubsubType)

	switch pubsubType {
	case pubsub.SubscriberTypeKafka:
		brokers := strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ",")
		topic := getEnv("KAFKA_USER_TOPIC", "user-events")
		groupID := getEnv("KAFKA_GROUP_ID", "task-service-group")
		return pubsub.NewSubscriber(pubsub.SubscriberConfig{
			Type:         pubsub.SubscriberTypeKafka,
			Handler:      handler,
			KafkaBrokers: brokers,
			KafkaTopic:   topic,
			KafkaGroupID: groupID,
		})

	default: // SQS
		awsEndpoint := getEnv("AWS_ENDPOINT", "http://localhost:4566")
		sqsQueueURL := getEnv("SQS_QUEUE_URL", "http://localhost:4566/000000000000/task-service-user-queue")

		cfg, err := config.LoadDefaultConfig(context.Background(),
			config.WithRegion("us-east-1"),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")),
			config.WithEndpointResolverWithOptions(aws.EndpointResolverWithOptionsFunc(
				func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{
						URL:           awsEndpoint,
						SigningRegion: "us-east-1",
					}, nil
				})),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to load AWS config: %w", err)
		}

		sqsClient := sqs.NewFromConfig(cfg)
		return pubsub.NewSubscriber(pubsub.SubscriberConfig{
			Type:        pubsub.SubscriberTypeSQS,
			Handler:     handler,
			SQSClient:   sqsClient,
			SQSQueueURL: sqsQueueURL,
		})
	}
}

func createPublisher() (pubsub.Publisher, error) {
	pubsubType := pubsub.ParsePublisherType(getEnv("PUBSUB_TYPE", "sns"))
	log.Printf("Using publisher type: %s", pubsubType)

	switch pubsubType {
	case pubsub.PublisherTypeKafka:
		brokers := strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ",")
		topic := getEnv("KAFKA_TASK_TOPIC", "task-events")
		return pubsub.NewPublisher(pubsub.PublisherConfig{
			Type:         pubsub.PublisherTypeKafka,
			KafkaBrokers: brokers,
			KafkaTopic:   topic,
		})

	default: // SNS
		awsEndpoint := getEnv("AWS_ENDPOINT", "http://localhost:4566")
		snsTopicArn := getEnv("SNS_TASK_TOPIC_ARN", "arn:aws:sns:us-east-1:000000000000:task-events")

		cfg, err := config.LoadDefaultConfig(context.Background(),
			config.WithRegion("us-east-1"),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")),
			config.WithEndpointResolverWithOptions(aws.EndpointResolverWithOptionsFunc(
				func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{
						URL:           awsEndpoint,
						SigningRegion: "us-east-1",
					}, nil
				})),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to load AWS config: %w", err)
		}

		snsClient := sns.NewFromConfig(cfg)
		return pubsub.NewPublisher(pubsub.PublisherConfig{
			Type:        pubsub.PublisherTypeSNS,
			SNSClient:   snsClient,
			SNSTopicArn: snsTopicArn,
		})
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
