package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	AWSRegion   string `json:"aws_region"`
	SNSTopicARN string `json:"sns_topic_arn"`
	SQSQueueURL string `json:"sqs_queue_url"`
}

func LoadConfig(filePath string) (*Config, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	config := &Config{}
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(config); err != nil {
		return nil, err
	}

	return config, nil
}

func (c *Config) Validate() error {
	if c.AWSRegion == "" {
		return fmt.Errorf("AWS region is required")
	}
	if c.SNSTopicARN == "" {
		return fmt.Errorf("SNS Topic ARN is required")
	}
	if c.SQSQueueURL == "" {
		return fmt.Errorf("SQS Queue URL is required")
	}
	return nil
}
