# go-sns-sqs-app

This project is a sample application built in Go that integrates with Amazon SNS (Simple Notification Service) and SQS (Simple Queue Service). The application demonstrates how to publish messages to an SNS topic and process messages from an SQS queue.

## Project Structure

```
go-sns-sqs-app
├── cmd
│   └── main.go          # Entry point of the application
├── internal
│   ├── config
│   │   └── config.go    # Configuration loading and validation
│   ├── queue
│   │   ├── sns.go       # SNS client and message publishing
│   │   └── sqs.go       # SQS client and message processing
│   └── handlers
│       └── message.go    # Message handling logic
├── pkg
│   └── models
│       └── message.go    # Data structures for messages
├── go.mod                # Module definition and dependencies
├── go.sum                # Dependency checksums
└── README.md             # Project documentation
```

## Setup Instructions

1. **Clone the repository:**
   ```bash
   git clone <repository-url>
   cd go-sns-sqs-app
   ```

2. **Install dependencies:**
   Ensure you have Go installed and run:
   ```bash
   go mod tidy
   ```

3. **Configure AWS Credentials:**
   Set up your AWS credentials and region in the `config.go` file or through environment variables.

4. **Run the application:**
   Execute the following command to start the application:
   ```bash
   go run cmd/main.go
   ```

## Usage

- The application will publish messages to the specified SNS topic and listen for messages from the configured SQS queue.
- Modify the `message.go` file in the `pkg/models` directory to define the structure of the messages you want to send and receive.

## License

This project is licensed under the MIT License. See the LICENSE file for details.