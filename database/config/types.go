package config

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	B  = 1
	KB = 1024
	MB = 1024 * KB
	GB = 1024 * MB
)

const (
	defaultEngineType            string        = "in_memory"
	defaultNetworkAddress        string        = "127.0.0.1:3223"
	defaultNetworkMaxConnections int           = 2
	defaultNetworkMaxMessageSize MessageSize   = 4 * KB
	defaultNetworkIdleTimeout    time.Duration = 5 * time.Minute
	defaultLoggingLevel          zapcore.Level = zap.InfoLevel
	defaultLoggingOutput         string        = "/log/output.log"
)

const (
	flagPath                  = "config_path"
	flagEngineType            = "engine_type"
	flagNetworkAddress        = "address"
	flagNetworkMaxMessageSize = "max_message_size"
	flagNetworkIdleTimeout    = "idle_timeout"
	flagLoggingLevel          = "log_level"
	flagLoggingOutput         = "log_output"
	flagNetworkMaxConnections = "max_connections"
)

type MessageSize int

func (s *MessageSize) UnmarshalText(text []byte) error {
	value := string(text)
	var multiplier int

	switch {
	case strings.HasSuffix(value, "GB"):
		multiplier = GB
		value = strings.TrimSuffix(value, "GB")
	case strings.HasSuffix(value, "MB"):
		multiplier = MB
		value = strings.TrimSuffix(value, "MB")
	case strings.HasSuffix(value, "KB"):
		multiplier = KB
		value = strings.TrimSuffix(value, "KB")
	case strings.HasSuffix(value, "B"):
		multiplier = B
		value = strings.TrimSuffix(value, "B")
	default:
		return fmt.Errorf("unsupported message size: %s", text)
	}

	size, err := strconv.Atoi(value)
	if err != nil {
		return err
	}

	if size <= 0 || size > math.MaxInt/multiplier {
		return fmt.Errorf("invalid message size: %s", text)
	}

	*s = MessageSize(size * multiplier)
	return nil
}

func (s MessageSize) MarshalText() ([]byte, error) {
	if s <= 0 {
		return nil, fmt.Errorf("invalid message size: %d", s)
	}

	switch {
	case s%GB == 0:
		return fmt.Appendf(nil, "%dGB", s/GB), nil
	case s%MB == 0:
		return fmt.Appendf(nil, "%dMB", s/MB), nil
	case s%KB == 0:
		return fmt.Appendf(nil, "%dKB", s/KB), nil
	default:
		return fmt.Appendf(nil, "%dB", s), nil
	}
}

type engineConfig struct {
	Type string `yaml:"type"`
}

type networkConfig struct {
	Address        string        `yaml:"address"`
	MaxConnections int           `yaml:"max_connections"`
	MaxMessageSize MessageSize   `yaml:"max_message_size"`
	IdleTimeout    time.Duration `yaml:"idle_timeout"`
}

type loggingConfig struct {
	Level  zap.AtomicLevel `yaml:"level"`
	Output string          `yaml:"output"`
}

type Config struct {
	Engine  engineConfig  `yaml:"engine"`
	Network networkConfig `yaml:"network"`
	Logging loggingConfig `yaml:"logging"`
}

func (c Config) Validate() error {
	if c.Engine.Type != defaultEngineType {
		return fmt.Errorf("only `in_memory` engine type supported, got %v", c.Engine.Type)
	}
	if c.Network.MaxConnections <= 0 {
		return fmt.Errorf("max_connections must be positive, got %d", c.Network.MaxConnections)
	}
	if c.Network.IdleTimeout < 0 {
		return fmt.Errorf("idle_timeout must be non-negative, got %s", c.Network.IdleTimeout)
	}
	return nil
}

type configFlags struct {
	Path                  string
	EngineType            string
	NetworkAddress        string
	NetworkMaxConnections int
	NetworkMaxMessageSize MessageSize
	NetworkIdleTimeout    time.Duration
	LoggingLevel          zap.AtomicLevel
	LoggingOutput         string
}
