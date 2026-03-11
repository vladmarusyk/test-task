package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

type ProductEvent struct {
	Event       string    `json:"event"`
	ProductID   string    `json:"product_id"`
	ProductName string    `json:"product_name"`
	Timestamp   time.Time `json:"timestamp"`
}

type SQSConsumer struct {
	client   *sqs.Client
	queueURL string
	logger   *slog.Logger
}

func NewSQSConsumer(ctx context.Context, endpoint, region, queueURL string, logger *slog.Logger) (*SQSConsumer, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region))
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	client := sqs.NewFromConfig(cfg, func(o *sqs.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	})

	return &SQSConsumer{
		client:   client,
		queueURL: queueURL,
		logger:   logger,
	}, nil
}

func (c *SQSConsumer) Start(ctx context.Context) error {
	c.logger.Info("consumer started", "queue_url", c.queueURL)

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("consumer stopped")
			return nil
		default:
			if err := c.poll(ctx); err != nil {
				if ctx.Err() != nil {
					return nil
				}
				c.logger.Error("poll failed", "error", err)

				select {
				case <-time.After(5 * time.Second):
				case <-ctx.Done():
					return nil
				}
			}
		}
	}
}

func (c *SQSConsumer) poll(ctx context.Context) error {
	out, err := c.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(c.queueURL),
		MaxNumberOfMessages: 10,
		WaitTimeSeconds:     20,
	})
	if err != nil {
		return fmt.Errorf("receive messages: %w", err)
	}

	for _, msg := range out.Messages {
		var event ProductEvent
		if err := json.Unmarshal([]byte(*msg.Body), &event); err != nil {
			c.logger.Error("bad message body", "error", err, "body", *msg.Body)
			// still delete to avoid poison-pill loop
		} else {
			c.logger.Info("product event received",
				"event", event.Event,
				"product_id", event.ProductID,
				"product_name", event.ProductName,
				"timestamp", event.Timestamp,
			)
		}

		if _, err := c.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
			QueueUrl:      aws.String(c.queueURL),
			ReceiptHandle: msg.ReceiptHandle,
		}); err != nil {
			c.logger.Error("failed to delete message", "error", err)
		}
	}

	return nil
}
