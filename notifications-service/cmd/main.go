package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"notifications-service/internal/config"
	"notifications-service/internal/consumer"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c, err := consumer.NewSQSConsumer(ctx, cfg.SQSEndpoint, cfg.AWSRegion, cfg.SQSQueueURL, logger)
	if err != nil {
		logger.Error("failed to create consumer", "error", err)
		os.Exit(1)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := c.Start(ctx); err != nil {
			logger.Error("consumer error", "error", err)
		}
	}()

	logger.Info("notifications-service started")

	<-quit
	logger.Info("shutting down…")
	cancel()
	logger.Info("notifications-service stopped")
}
