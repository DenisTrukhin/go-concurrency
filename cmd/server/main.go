package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/go-concurrency/database/config"
	"github.com/go-concurrency/database/network"
	"go.uber.org/zap"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	flags := config.ParseFlags()
	cfg, err := config.LoadConfig(logger, flags)
	if err != nil {
		logger.Error("fail to load config", zap.Error(err))
		return
	}

	done := make(chan struct{})

	go func() {
		defer close(done)
		func() {
			nw := network.NewNetwork(logger, cfg)
			nw.RunServer(cfg)
		}()
	}()

	select {
	case <-ctx.Done():
		logger.Info("Session interrupted")
	case <-done:
		logger.Info("Session stopped")
	}
}
