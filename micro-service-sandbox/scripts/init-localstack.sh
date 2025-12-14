#!/bin/bash

set -e

LOCALSTACK_HOST=${LOCALSTACK_HOST:-localhost}
LOCALSTACK_PORT=${LOCALSTACK_PORT:-4566}
AWS_REGION=${AWS_REGION:-us-east-1}

echo "Waiting for LocalStack to be ready..."
until aws --endpoint-url=http://${LOCALSTACK_HOST}:${LOCALSTACK_PORT} sns list-topics --region ${AWS_REGION} 2>/dev/null; do
    echo "LocalStack is not ready yet..."
    sleep 2
done

echo "Creating SNS topic..."
TOPIC_ARN=$(aws --endpoint-url=http://${LOCALSTACK_HOST}:${LOCALSTACK_PORT} \
    sns create-topic \
    --name user-events \
    --region ${AWS_REGION} \
    --output text --query 'TopicArn')

echo "Created SNS topic: ${TOPIC_ARN}"

echo "Creating SQS queue..."
QUEUE_URL=$(aws --endpoint-url=http://${LOCALSTACK_HOST}:${LOCALSTACK_PORT} \
    sqs create-queue \
    --queue-name task-service-user-queue \
    --region ${AWS_REGION} \
    --output text --query 'QueueUrl')

echo "Created SQS queue: ${QUEUE_URL}"

echo "Getting queue ARN..."
QUEUE_ARN=$(aws --endpoint-url=http://${LOCALSTACK_HOST}:${LOCALSTACK_PORT} \
    sqs get-queue-attributes \
    --queue-url ${QUEUE_URL} \
    --attribute-names QueueArn \
    --region ${AWS_REGION} \
    --output text --query 'Attributes.QueueArn')

echo "Queue ARN: ${QUEUE_ARN}"

echo "Subscribing SQS queue to SNS topic..."
aws --endpoint-url=http://${LOCALSTACK_HOST}:${LOCALSTACK_PORT} \
    sns subscribe \
    --topic-arn ${TOPIC_ARN} \
    --protocol sqs \
    --notification-endpoint ${QUEUE_ARN} \
    --region ${AWS_REGION}

echo "LocalStack initialization completed!"
echo "SNS Topic ARN: ${TOPIC_ARN}"
echo "SQS Queue URL: ${QUEUE_URL}"
