package main

import (
	"fmt"
	"go-sns-sqs-app/internal/config"
	"log"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sns"
	"github.com/aws/aws-sdk-go/service/sqs"
)

func publishMessage(snsClient *sns.SNS, topicArn string, messageNumber int) error {
	message := fmt.Sprintf("Hello from Go! Message #%d at %s", messageNumber, time.Now().Format(time.RFC3339))
	log.Printf("Publishing message: %s", message)

	publishInput := &sns.PublishInput{
		Message:                aws.String(message),
		TopicArn:               aws.String(topicArn),
		MessageGroupId:         aws.String("group1"),
		MessageDeduplicationId: aws.String(fmt.Sprintf("%s-%d", time.Now().Format("20060102150405"), messageNumber)),
	}

	publishOutput, err := snsClient.Publish(publishInput)
	if err != nil {
		return fmt.Errorf("failed to publish message: %v", err)
	}

	log.Printf("Message #%d published with ID: %s", messageNumber, *publishOutput.MessageId)
	return nil
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Println("Starting application...")

	// Load configuration
	cfg, err := config.LoadConfig("../config.json")
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	log.Printf("Loaded configuration: Region=%s, SNS Topic=%s", cfg.AWSRegion, cfg.SNSTopicARN)

	// Initialize AWS session
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(cfg.AWSRegion),
	})
	if err != nil {
		log.Fatalf("failed to create session: %v", err)
	}

	// Initialize SNS and SQS clients
	snsClient := sns.New(sess)
	sqsClient := sqs.New(sess)

	// Publish multiple messages to SNS
	numMessages := 5
	log.Printf("Publishing %d messages...", numMessages)

	for i := 1; i <= numMessages; i++ {
		if err := publishMessage(snsClient, cfg.SNSTopicARN, i); err != nil {
			log.Printf("Error publishing message #%d: %v", i, err)
		}
		// Small delay between messages
		time.Sleep(time.Second)
	}

	log.Printf("Finished publishing %d messages", numMessages)

	// Receive messages from SQS
	log.Println("Waiting for messages... (will check every 5 seconds, press Ctrl+C to exit)")

	// Set a shorter polling time for testing
	for {
		log.Println("Checking for new messages...")
		result, err := sqsClient.ReceiveMessage(&sqs.ReceiveMessageInput{
			QueueUrl:            aws.String(cfg.SQSQueueURL),
			MaxNumberOfMessages: aws.Int64(10), // Receive up to 10 messages at once
			WaitTimeSeconds:     aws.Int64(5),  // Wait 5 seconds instead of 20
		})

		if err != nil {
			log.Printf("Failed to receive message: %v", err)
			continue
		}

		if len(result.Messages) == 0 {
			log.Println("No messages received in this poll")
			continue
		}

		for _, message := range result.Messages {
			// Process the message
			log.Printf("Received message: %s", *message.Body)

			// Delete the message
			_, err := sqsClient.DeleteMessage(&sqs.DeleteMessageInput{
				QueueUrl:      aws.String(cfg.SQSQueueURL),
				ReceiptHandle: message.ReceiptHandle,
			})

			if err != nil {
				log.Printf("Failed to delete message: %v", err)
			} else {
				log.Println("Successfully deleted message from queue")
			}
		}
	}
}
