package config

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"go.uber.org/zap"
	"go.yaml.in/yaml/v3"
)

const (
	defaultEngineType            = "in_memory"
	defaultNetworkAddress        = "127.0.0.1:3223"
	defaultNetworkMaxConnections = 2
	defaultNetworkMaxMessageSize = "4KB"
	defaultNetworkIdleTimeout    = "5m"
	defaultLoggingLevel          = "info"
	defaultLoggingOutput         = "/log/output.log"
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

type Config struct {
	Engine  engineConfig  `yaml:"engine"`
	Network networkConfig `yaml:"network"`
	Logging loggingConfig `yaml:"logging"`
}

type engineConfig struct {
	Type string `yaml:"type"`
}

type networkConfig struct {
	Address        string `yaml:"address"`
	MaxConnections int    `yaml:"max_connections"`
	MaxMessageSize string `yaml:"max_message_size"`
	IdleTimeout    string `yaml:"idle_timeout"`
}

type loggingConfig struct {
	Level  string `yaml:"level"`
	Output string `yaml:"output"`
}

type configFlags struct {
	Path                  string
	EngineType            string
	NetworkAddress        string
	NetworkMaxConnections int
	NetworkMaxMessageSize string
	NetworkIdleTimeout    string
	LoggingLevel          string
	LoggingOutput         string
}

func ParseFlags() configFlags {
	var flags configFlags
	flag.StringVar(&flags.Path, flagPath, "", "path to the YAML configuration file")
	flag.StringVar(&flags.EngineType, flagEngineType, defaultEngineType, fmt.Sprintf("engine type (default: %v)", defaultEngineType))
	flag.StringVar(&flags.NetworkAddress, flagNetworkAddress, defaultNetworkAddress, fmt.Sprintf("server address (default: %v)", defaultNetworkAddress))
	flag.StringVar(&flags.NetworkMaxMessageSize, flagNetworkMaxMessageSize, defaultNetworkMaxMessageSize, fmt.Sprintf("max message size (default: %v)", defaultNetworkMaxMessageSize))
	flag.StringVar(&flags.NetworkIdleTimeout, flagNetworkIdleTimeout, defaultNetworkIdleTimeout, fmt.Sprintf("how long server waits for actions (default: %v)", defaultNetworkIdleTimeout))
	flag.StringVar(&flags.LoggingLevel, flagLoggingLevel, defaultLoggingLevel, fmt.Sprintf("logging level (default: %v)", defaultLoggingLevel))
	flag.StringVar(&flags.LoggingOutput, flagLoggingOutput, defaultLoggingOutput, fmt.Sprintf("path to logging file (default: %v)", defaultLoggingOutput))
	flag.IntVar(&flags.NetworkMaxConnections, flagNetworkMaxConnections, defaultNetworkMaxConnections, fmt.Sprintf("max amount of simultaneous connections (default: %v)", defaultNetworkMaxConnections))
	flag.Parse()
	return flags
}

func LoadConfig(logger *zap.Logger, flags configFlags) (Config, error) {
	path := flags.Path
	if path == "" {
		_, sourceFile, _, ok := runtime.Caller(0)
		if !ok {
			return Config{}, errors.New("fail to determine source filepath")
		}
		path = filepath.Join(filepath.Dir(sourceFile), "config.yaml")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("fail to read config file: %w", err)
	}

	cfg := Config{
		Engine: engineConfig{Type: defaultEngineType},
		Network: networkConfig{
			Address:        defaultNetworkAddress,
			MaxConnections: defaultNetworkMaxConnections,
			MaxMessageSize: defaultNetworkMaxMessageSize,
			IdleTimeout:    defaultNetworkIdleTimeout,
		},
		Logging: loggingConfig{
			Level:  defaultLoggingLevel,
			Output: defaultLoggingOutput,
		},
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("fail to parse config: %q: %w", path, err)
	}

	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case flagEngineType:
			cfg.Engine.Type = flags.EngineType
		case flagNetworkAddress:
			cfg.Network.Address = flags.NetworkAddress
		case flagNetworkMaxConnections:
			cfg.Network.MaxConnections = flags.NetworkMaxConnections
		case flagNetworkMaxMessageSize:
			cfg.Network.MaxMessageSize = flags.NetworkMaxMessageSize
		case flagNetworkIdleTimeout:
			cfg.Network.IdleTimeout = flags.NetworkIdleTimeout
		case flags.LoggingLevel:
			cfg.Logging.Level = flags.LoggingLevel
		case flagLoggingOutput:
			cfg.Logging.Output = flags.LoggingOutput
		}
	})

	return cfg, nil
}
