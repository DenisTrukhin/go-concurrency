package network

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"

	"go.uber.org/zap"

	"github.com/go-concurrency/database"
	"github.com/go-concurrency/database/config"
	"github.com/go-concurrency/utils"
)

type Network interface {
	RunServer(cfg config.Config) error
}

type network struct {
	db             database.Database
	sem            *utils.Semaphore
	logger         *zap.Logger
	idleTimeout    time.Duration
	maxMessageSize int
}

func (n *network) handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReaderSize(conn, n.maxMessageSize)

	for {
		if n.idleTimeout > 0 {
			deadline := time.Now().Add(n.idleTimeout)
			if err := conn.SetReadDeadline(deadline); err != nil {
				n.logger.Error("Failed to set read deadline", zap.Error(err))
				return
			}
		}
		data, err := reader.ReadSlice('\n')
		if err != nil {
			switch {
			case errors.Is(err, bufio.ErrBufferFull):
				n.logger.Warn("Message max size exceeded")
			case errors.Is(err, os.ErrDeadlineExceeded):
				n.logger.Info("Client idle timeout")
			case errors.Is(err, io.EOF):
				n.logger.Info("Client disconnected")
			default:
				n.logger.Error("Reading error", zap.Error(err))
			}
			return
		}

		// bufio.NewReaderSize has minimum 16B buffer
		if len(data) > n.maxMessageSize {
			n.logger.Warn("Message max size exceeded")
			return
		}

		query := string(data)
		n.logger.Info("Received data", zap.String("query", query))

		var response string
		output, err := n.db.ProcessQuery(query)
		if err != nil {
			n.logger.Error("Operation failed", zap.Error(err))
			response = "failed: " + err.Error()
		} else {
			n.logger.Info("OK", zap.String("output", output))
			response = output
		}

		_, err = conn.Write([]byte(response + "\n"))
		if err != nil {
			n.logger.Error("Write error", zap.Error(err))
			return
		}
	}
}

func (n *network) RunServer(cfg config.Config) error {
	listener, err := net.Listen("tcp", cfg.Network.Address)
	if err != nil {
		return fmt.Errorf("fail to start server: %w", err)
	}
	defer listener.Close()
	n.serve(listener)
	return nil
}

func (n *network) serve(listener net.Listener) {
	n.logger.Info("Database server started")

	for {
		conn, err := listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			n.logger.Error("Fail to receive connection", zap.Error(err))
			continue
		}
		go func() {
			defer func() {
				if rcv := recover(); rcv != nil {
					n.logger.Error("Panic in connection handler occured", zap.Any("panic", rcv))
				}
			}()

			n.sem.Acquire()
			defer n.sem.Release()

			n.handleConnection(conn)
		}()
	}
}

func NewNetwork(logger *zap.Logger, cfg config.Config) *network {
	return &network{
		db:             database.NewDatabase(),
		sem:            utils.NewSemaphore(cfg.Network.MaxConnections),
		logger:         logger,
		idleTimeout:    cfg.Network.IdleTimeout,
		maxMessageSize: int(cfg.Network.MaxMessageSize),
	}
}
