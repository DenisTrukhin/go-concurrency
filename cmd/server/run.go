package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/go-concurrency/database"
	"github.com/go-concurrency/database/config"
	"github.com/go-concurrency/database/network"
	"go.uber.org/zap"
)

func initLogger(level zap.AtomicLevel, output string) (*zap.Logger, error) {
	const logDirMode os.FileMode = 0755

	logDir := filepath.Dir(output)
	if err := os.MkdirAll(logDir, logDirMode); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	loggerConfig := zap.NewProductionConfig()
	loggerConfig.Level = level
	loggerConfig.OutputPaths = []string{output}

	logger, err := loggerConfig.Build()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}
	return logger, nil
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	flags := config.ParseFlags()
	cfg, err := config.LoadConfig(flags)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	logger, err := initLogger(cfg.Logging.Level, cfg.Logging.Output)
	if err != nil {
		return err
	}
	defer logger.Sync()

	errChan := make(chan error, 1)

	go func() {
		defer close(errChan)
		db := database.NewDatabase()
		handler := func(request string) string {
			result, err := db.ProcessQuery(request)
			if err != nil {
				logger.Error("Operation failed", zap.Error(err))
				return "failed: " + err.Error()
			}
			return result
		}
		nw := network.NewNetwork(logger, cfg.Network, handler)
		errChan <- nw.RunServer()
	}()

	select {
	case <-ctx.Done():
		logger.Info("Session interrupted")
		return nil
	case err := <-errChan:
		return err
	}
}
