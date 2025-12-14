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
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/micro-service-sandbox/services/comment-service/internal/handler"
	"github.com/micro-service-sandbox/services/comment-service/internal/model"
	"github.com/micro-service-sandbox/services/comment-service/internal/pubsub"
	"github.com/micro-service-sandbox/services/comment-service/internal/repository"
	"github.com/micro-service-sandbox/services/comment-service/pb"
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
	dbName := getEnv("DB_NAME", "commentdb")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(&model.Comment{}, &model.User{}, &model.Task{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Repositories
	commentRepo := repository.NewCommentRepository(db)
	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)

	// Create event handlers
	userEventHandler := createUserEventHandler(userRepo)
	taskEventHandler := createTaskEventHandler(taskRepo)

	// Start subscribers
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	userSubscriber, err := createUserSubscriber(userEventHandler)
	if err != nil {
		log.Fatalf("Failed to create user subscriber: %v", err)
	}

	taskSubscriber, err := createTaskSubscriber(taskEventHandler)
	if err != nil {
		log.Fatalf("Failed to create task subscriber: %v", err)
	}

	go func() {
		if err := userSubscriber.Start(ctx); err != nil && err != context.Canceled {
			log.Printf("User subscriber error: %v", err)
		}
	}()

	go func() {
		if err := taskSubscriber.Start(ctx); err != nil && err != context.Canceled {
			log.Printf("Task subscriber error: %v", err)
		}
	}()

	// gRPC handler
	commentHandler := handler.NewCommentHandler(commentRepo, userRepo, taskRepo)

	// gRPC server
	grpcPort := getEnv("GRPC_PORT", "50053")
	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	server := grpc.NewServer()
	pb.RegisterCommentServiceServer(server, commentHandler)
	reflection.Register(server)

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down...")
		cancel()
		userSubscriber.Close()
		taskSubscriber.Close()
		server.GracefulStop()
	}()

	log.Printf("Comment service starting on port %s", grpcPort)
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
			log.Printf("User synced: %s (%s)", user.ID, user.Name)

		case pubsub.UserEventTypeDeleted:
			if err := userRepo.Delete(ctx, event.UserID); err != nil {
				return err
			}
			log.Printf("User deleted: %s", event.UserID)
		}
		return nil
	}
}

func createTaskEventHandler(taskRepo repository.TaskRepository) pubsub.TaskEventHandler {
	return func(ctx context.Context, event pubsub.TaskEvent) error {
		switch event.EventType {
		case pubsub.TaskEventTypeCreated, pubsub.TaskEventTypeUpdated:
			task := &model.Task{
				ID:   event.TaskID,
				Name: event.TaskName,
			}
			if err := taskRepo.Upsert(ctx, task); err != nil {
				return err
			}
			log.Printf("Task synced: %s (%s)", task.ID, task.Name)

		case pubsub.TaskEventTypeDeleted:
			if err := taskRepo.Delete(ctx, event.TaskID); err != nil {
				return err
			}
			log.Printf("Task deleted: %s", event.TaskID)
		}
		return nil
	}
}

func createUserSubscriber(handler pubsub.UserEventHandler) (pubsub.Subscriber, error) {
	pubsubType := getEnv("PUBSUB_TYPE", "sqs")
	log.Printf("Using subscriber type for users: %s", pubsubType)

	if pubsubType == "kafka" {
		brokers := strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ",")
		topic := getEnv("KAFKA_USER_TOPIC", "user-events")
		groupID := getEnv("KAFKA_GROUP_ID", "comment-service-group")
		return pubsub.NewKafkaUserSubscriber(brokers, topic, groupID, handler), nil
	}

	// SQS
	awsEndpoint := getEnv("AWS_ENDPOINT", "http://localhost:4566")
	sqsQueueURL := getEnv("SQS_USER_QUEUE_URL", "http://localhost:4566/000000000000/comment-service-user-queue")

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
	return pubsub.NewSQSUserSubscriber(sqsClient, sqsQueueURL, handler), nil
}

func createTaskSubscriber(handler pubsub.TaskEventHandler) (pubsub.Subscriber, error) {
	pubsubType := getEnv("PUBSUB_TYPE", "sqs")
	log.Printf("Using subscriber type for tasks: %s", pubsubType)

	if pubsubType == "kafka" {
		brokers := strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ",")
		topic := getEnv("KAFKA_TASK_TOPIC", "task-events")
		groupID := getEnv("KAFKA_GROUP_ID", "comment-service-group")
		return pubsub.NewKafkaTaskSubscriber(brokers, topic, groupID, handler), nil
	}

	// SQS
	awsEndpoint := getEnv("AWS_ENDPOINT", "http://localhost:4566")
	sqsQueueURL := getEnv("SQS_TASK_QUEUE_URL", "http://localhost:4566/000000000000/comment-service-task-queue")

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
	return pubsub.NewSQSTaskSubscriber(sqsClient, sqsQueueURL, handler), nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
