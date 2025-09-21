package handlers

import (
	"context"
	"encoding/json"
	"log"

	"go-sns-sqs-app/pkg/models"

	"github.com/aws/aws-sdk-go/service/sqs"
)

// MessageHandler handles incoming messages from SQS
type MessageHandler struct {
	SQSClient *sqs.SQS
}

// NewMessageHandler creates a new MessageHandler
func NewMessageHandler(sqsClient *sqs.SQS) *MessageHandler {
	return &MessageHandler{
		SQSClient: sqsClient,
	}
}

// ProcessMessage processes an incoming SQS message
func (h *MessageHandler) ProcessMessage(ctx context.Context, msg *sqs.Message) error {
	var message models.Message
	if err := json.Unmarshal([]byte(*msg.Body), &message); err != nil {
		log.Printf("Error unmarshalling message: %v", err)
		return err
	}

	// Add your business logic here
	log.Printf("Processing message: %+v", message)

	return nil
}
