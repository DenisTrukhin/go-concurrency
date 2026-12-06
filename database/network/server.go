package network

import (
	"bufio"
	"errors"
	"io"
	"net"

	"go.uber.org/zap"

	"github.com/go-concurrency/database"
	"github.com/go-concurrency/utils"
)

type Network interface {
	RunServer()
}

type network struct {
	db     database.Database
	sem    *utils.Semaphore
	logger *zap.Logger
}

func (n *network) handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {
		query, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				n.logger.Info("Client disconnected")
				return
			}
			n.logger.Error("Reading error", zap.Error(err))
			return
		}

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

func (n *network) RunServer() {
	listener, err := net.Listen("tcp", "127.0.0.1:3223")
	if err != nil {
		n.logger.Error("Server not started", zap.Error(err))
		return
	}
	defer listener.Close()
	n.logger.Info("Database server started")

	for {
		conn, err := listener.Accept()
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

func NewNetwork(logger *zap.Logger) *network {
	return &network{db: database.NewDatabase(), sem: utils.NewSemaphore(2), logger: logger}
}
