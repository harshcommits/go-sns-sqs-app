# Go SNS/SQS Sample Application

This is a sample application demonstrating how to use AWS SNS (Simple Notification Service) and SQS (Simple Queue Service) with Go.

## Architecture

- SNS Topic publishes messages to subscribed SQS queues
- SQS queue processes messages asynchronously
- Handlers process messages from the queue

## Prerequisites

- Go 1.20 or higher
- AWS credentials configured
- AWS SNS topic and SQS queue already created

## Configuration

Set the following environment variables:
```bash
export AWS_REGION=us-west-2
export SNS_TOPIC_ARN=arn:aws:sns:us-west-2:123456789012:MyTopic
export SQS_QUEUE_URL=https://sqs.us-west-2.amazonaws.com/123456789012/MyQueue
```

## Project Structure

```
.
├── cmd
│   └── main.go            # Application entry point
├── internal
│   ├── config            # Configuration management
│   ├── queue             # SNS/SQS implementations
│   └── handlers          # Message handlers
└── pkg
    └── models            # Shared data models
```

## Running the Application

1. Build the application:
```bash
go build -o app cmd/main.go
```

2. Run the application:
```bash
./app
```

## Features

- Publishes messages to SNS topic
- Subscribes to SQS queue
- Processes messages asynchronously
- Handles message deletion after processing
- Implements error handling and retries

## Message Flow

1. Publisher sends message to SNS topic
2. SNS fans out message to subscribed SQS queues
3. Application consumes messages from SQS queue
4. Messages are processed by handlers
5. Successful messages are deleted from queue

## Error Handling

- Failed messages return to queue after visibility timeout
- Dead Letter Queue (DLQ) configured for messages that fail processing multiple times
- Exponential backoff for retries