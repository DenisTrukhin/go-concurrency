package main

import (
	"context"
	"os/signal"
	"syscall"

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
		RunClient(logger)
	}()

	select {
	case <-ctx.Done():
		logger.Info("Session interrupted")
	case <-done:
		logger.Info("Client stopped")
	}
}
