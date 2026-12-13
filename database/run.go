package database

import (
	"bufio"
	"os"

	"go.uber.org/zap"
)

func Run(logger *zap.Logger) error {
	db := newDatabase()
	scanner := bufio.NewScanner(os.Stdin)
	logger.Info("Session started, waiting for query input")

	for scanner.Scan() {
		output, err := db.ProcessQuery(scanner.Text())
		if err != nil {
			logger.Error("Operation failed", zap.Error(err))
		} else {
			logger.Info("OK!", zap.String("output", output))
		}
	}

	if err := scanner.Err(); err != nil {
		logger.Error("Fail to receive input", zap.Error(err))
		return err
	}

	return nil
}
