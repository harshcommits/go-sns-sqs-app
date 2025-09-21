package queue

import (
	"encoding/json"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sqs"
)

type SQSClient struct {
	svc *sqs.SQS
}

func NewSQSClient(region string) *SQSClient {
	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String(region),
	}))
	return &SQSClient{
		svc: sqs.New(sess),
	}
}

func (c *SQSClient) SendMessage(queueURL string, message interface{}) error {
	msgBody, err := json.Marshal(message)
	if err != nil {
		return err
	}

	_, err = c.svc.SendMessage(&sqs.SendMessageInput{
		QueueUrl:    aws.String(queueURL),
		MessageBody: aws.String(string(msgBody)),
	})
	return err
}

func (c *SQSClient) ReceiveMessages(queueURL string) ([]*sqs.Message, error) {
	result, err := c.svc.ReceiveMessage(&sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(queueURL),
		MaxNumberOfMessages: aws.Int64(10),
		WaitTimeSeconds:     aws.Int64(20),
	})
	if err != nil {
		return nil, err
	}
	return result.Messages, nil
}

func (c *SQSClient) DeleteMessage(queueURL string, receiptHandle string) error {
	_, err := c.svc.DeleteMessage(&sqs.DeleteMessageInput{
		QueueUrl:      aws.String(queueURL),
		ReceiptHandle: aws.String(receiptHandle),
	})
	return err
}
