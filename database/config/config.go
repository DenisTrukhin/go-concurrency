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

func ParseFlags() configFlags {
	var flags configFlags
	flag.StringVar(&flags.Path, flagPath, "", "path to the YAML configuration file")
	flag.StringVar(&flags.EngineType, flagEngineType, defaultEngineType, "engine type")
	flag.StringVar(&flags.NetworkAddress, flagNetworkAddress, defaultNetworkAddress, "server address")
	flag.TextVar(&flags.NetworkMaxMessageSize, flagNetworkMaxMessageSize, defaultNetworkMaxMessageSize, "max message size")
	flag.DurationVar(&flags.NetworkIdleTimeout, flagNetworkIdleTimeout, defaultNetworkIdleTimeout, "how long server waits for actions")
	flag.TextVar(&flags.LoggingLevel, flagLoggingLevel, zap.NewAtomicLevelAt(defaultLoggingLevel), "logging level")
	flag.StringVar(&flags.LoggingOutput, flagLoggingOutput, defaultLoggingOutput, "path to logging file")
	flag.IntVar(&flags.NetworkMaxConnections, flagNetworkMaxConnections, defaultNetworkMaxConnections, "max amount of simultaneous connections")
	flag.Parse()
	return flags
}

func LoadConfig(flags configFlags) (Config, error) {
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
			Level:  zap.NewAtomicLevelAt(defaultLoggingLevel),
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
		case flagLoggingLevel:
			cfg.Logging.Level = flags.LoggingLevel
		case flagLoggingOutput:
			cfg.Logging.Output = flags.LoggingOutput
		}
	})

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}
