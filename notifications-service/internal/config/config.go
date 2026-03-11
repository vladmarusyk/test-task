package config

import "os"

type Config struct {
	SQSEndpoint string
	SQSQueueURL string
	AWSRegion   string
}

func Load() (*Config, error) {
	return &Config{
		SQSEndpoint: getEnv("SQS_ENDPOINT", "http://localhost:4566"),
		SQSQueueURL: getEnv("SQS_QUEUE_URL", "http://localhost:4566/000000000000/product-events"),
		AWSRegion:   getEnv("AWS_REGION", "us-east-1"),
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
