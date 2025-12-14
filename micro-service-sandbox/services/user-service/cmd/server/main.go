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
	"github.com/micro-service-sandbox/services/user-service/internal/handler"
	"github.com/micro-service-sandbox/services/user-service/internal/model"
	"github.com/micro-service-sandbox/services/user-service/internal/pubsub"
	"github.com/micro-service-sandbox/services/user-service/internal/repository"
	"github.com/micro-service-sandbox/services/user-service/pb"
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
	dbName := getEnv("DB_NAME", "userdb")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Create publisher based on PUBSUB_TYPE environment variable
	publisher, err := createPublisher()
	if err != nil {
		log.Fatalf("Failed to create publisher: %v", err)
	}
	defer publisher.Close()

	// Repository and handler
	repo := repository.NewUserRepository(db)
	userHandler := handler.NewUserHandler(repo, publisher)

	// gRPC server
	grpcPort := getEnv("GRPC_PORT", "50051")
	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	server := grpc.NewServer()
	pb.RegisterUserServiceServer(server, userHandler)
	reflection.Register(server)

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down...")
		publisher.Close()
		server.GracefulStop()
	}()

	log.Printf("User service starting on port %s", grpcPort)
	if err := server.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func createPublisher() (pubsub.Publisher, error) {
	pubsubType := pubsub.ParsePublisherType(getEnv("PUBSUB_TYPE", "sns"))
	log.Printf("Using publisher type: %s", pubsubType)

	switch pubsubType {
	case pubsub.PublisherTypeKafka:
		brokers := strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ",")
		topic := getEnv("KAFKA_TOPIC", "user-events")
		return pubsub.NewPublisher(pubsub.PublisherConfig{
			Type:         pubsub.PublisherTypeKafka,
			KafkaBrokers: brokers,
			KafkaTopic:   topic,
		})

	default: // SNS
		awsEndpoint := getEnv("AWS_ENDPOINT", "http://localhost:4566")
		snsTopicArn := getEnv("SNS_TOPIC_ARN", "arn:aws:sns:us-east-1:000000000000:user-events")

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
