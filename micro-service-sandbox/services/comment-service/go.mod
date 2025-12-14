module github.com/micro-service-sandbox/services/comment-service

go 1.23

require (
	github.com/aws/aws-sdk-go-v2 v1.24.0
	github.com/aws/aws-sdk-go-v2/config v1.26.1
	github.com/aws/aws-sdk-go-v2/credentials v1.16.12
	github.com/aws/aws-sdk-go-v2/service/sqs v1.29.5
	github.com/google/uuid v1.6.0
	github.com/segmentio/kafka-go v0.4.47
	google.golang.org/grpc v1.67.0
	google.golang.org/protobuf v1.34.2
	gorm.io/driver/postgres v1.5.4
	gorm.io/gorm v1.25.5
)
