package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
)

func RunClient(logger *zap.Logger) {
	address := "127.0.0.1:3223"
	conn, err := net.Dial("tcp", address)
	if err != nil {
		logger.Error("Fail to connect to server", zap.Error(err))
		return
	}
	defer conn.Close()

	logger.Info("Connected to server", zap.String("address", address))

	cliReader := bufio.NewReader(os.Stdin)
	tcpReader := bufio.NewReader(conn)
	for {
		fmt.Print("> ")
		input, err := cliReader.ReadString('\n')
		if err != nil {
			logger.Error("Input error", zap.Error(err))
			continue
		}

		_, err = conn.Write([]byte(input))
		if err != nil {
			logger.Error("Fail to send command", zap.Error(err))
			continue
		}

		response, err := tcpReader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				logger.Info("Server disconnected")
				return
			}
			logger.Error("Fail to receive data from server", zap.Error(err))
			continue
		}

		fmt.Print(string(response))
	}
}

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
