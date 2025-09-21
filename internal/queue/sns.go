package queue

import (
    "context"
    "encoding/json"
    "github.com/aws/aws-sdk-go/aws"
    "github.com/aws/aws-sdk-go/aws/session"
    "github.com/aws/aws-sdk-go/service/sns"
    "log"
)

type SNSClient struct {
    client *sns.SNS
}

func NewSNSClient(region string) *SNSClient {
    sess := session.Must(session.NewSession(&aws.Config{
        Region: aws.String(region),
    }))
    return &SNSClient{
        client: sns.New(sess),
    }
}

func (s *SNSClient) PublishMessage(topicArn string, message interface{}) error {
    messageBody, err := json.Marshal(message)
    if err != nil {
        return err
    }

    input := &sns.PublishInput{
        Message:  aws.String(string(messageBody)),
        TopicArn: aws.String(topicArn),
    }

    _, err = s.client.PublishWithContext(context.Background(), input)
    if err != nil {
        log.Printf("Failed to publish message: %v", err)
        return err
    }

    return nil
}