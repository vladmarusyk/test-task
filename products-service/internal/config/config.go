package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port           int
	DatabaseURL    string
	SQSEndpoint    string
	SQSQueueURL    string
	AWSRegion      string
	MigrationsPath string
}

func Load() (*Config, error) {
	port, err := strconv.Atoi(getEnv("PORT", "8080"))
	if err != nil {
		return nil, fmt.Errorf("invalid PORT: %w", err)
	}

	return &Config{
		Port:           port,
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/products?sslmode=disable"),
		SQSEndpoint:    getEnv("SQS_ENDPOINT", "http://localhost:4566"),
		SQSQueueURL:    getEnv("SQS_QUEUE_URL", "http://localhost:4566/000000000000/product-events"),
		AWSRegion:      getEnv("AWS_REGION", "us-east-1"),
		MigrationsPath: getEnv("MIGRATIONS_PATH", "file://migrations"),
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
