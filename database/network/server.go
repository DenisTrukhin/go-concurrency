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

	"github.com/go-concurrency/database/config"
	"github.com/go-concurrency/utils"
)

type Network interface {
	RunServer(cfg config.Config) error
}

type Handler func(request string) string

type network struct {
	handler        Handler
	sem            *utils.Semaphore
	logger         *zap.Logger
	address        string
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

		response := n.handler(query)

		_, err = conn.Write([]byte(response + "\n"))
		if err != nil {
			n.logger.Error("Write error", zap.Error(err))
			return
		}
	}
}

func (n *network) RunServer() error {
	listener, err := net.Listen("tcp", n.address)
	if err != nil {
		return fmt.Errorf("fail to start server: %w", err)
	}
	defer listener.Close()
	n.serve(listener)
	return nil
}

func (n *network) serve(listener net.Listener) {
	n.logger.Info("Server started")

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

func NewNetwork(logger *zap.Logger, cfg config.NetworkConfig, handler Handler) *network {
	return &network{
		handler:        handler,
		sem:            utils.NewSemaphore(cfg.MaxConnections),
		logger:         logger,
		address:        cfg.Address,
		idleTimeout:    cfg.IdleTimeout,
		maxMessageSize: int(cfg.MaxMessageSize),
	}
}
