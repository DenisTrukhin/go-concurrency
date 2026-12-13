package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/go-concurrency/database"
	"go.uber.org/zap"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	done := make(chan struct{})

	go func() {
		defer close(done)
		if err := database.Run(logger); err != nil {
			logger.Error("Process failed", zap.Error(err))
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("Session interrupted")
	case <-done:
		logger.Info("Session stopped")
	}
}
