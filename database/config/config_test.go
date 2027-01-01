package config

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func loadTestConfig(t *testing.T, yaml string, args ...string) (Config, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(yaml), 0600))

	// ParseFlags and LoadConfig share the global flag set.
	oldFlags, oldArgs := flag.CommandLine, os.Args
	defer func() { flag.CommandLine, os.Args = oldFlags, oldArgs }()
	flag.CommandLine = flag.NewFlagSet("server", flag.PanicOnError)
	os.Args = append([]string{"server", "-config_path=" + path}, args...)
	return LoadConfig(ParseFlags())
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := loadTestConfig(t, "")
	require.NoError(t, err)
	require.Equal(t, "in_memory", cfg.Engine.Type)
	require.Equal(t, "127.0.0.1:3223", cfg.Network.Address)
	require.Equal(t, 2, cfg.Network.MaxConnections)
	require.Equal(t, MessageSize(4*KB), cfg.Network.MaxMessageSize)
	require.Equal(t, 5*time.Minute, cfg.Network.IdleTimeout)
	require.Equal(t, zap.InfoLevel, cfg.Logging.Level.Level())
	require.Equal(t, "/log/output.log", cfg.Logging.Output)
}

func TestLoadConfigValid(t *testing.T) {
	cfg, err := loadTestConfig(t, `
engine:
  type: in_memory
network:
  address: "localhost:9000"
  max_connections: 12
  max_message_size: 2MB
  idle_timeout: 45s
logging:
  level: debug
  output: server.log
`)
	require.NoError(t, err)
	require.Equal(t, "in_memory", cfg.Engine.Type)
	require.Equal(t, "localhost:9000", cfg.Network.Address)
	require.Equal(t, 12, cfg.Network.MaxConnections)
	require.Equal(t, MessageSize(2*MB), cfg.Network.MaxMessageSize)
	require.Equal(t, 45*time.Second, cfg.Network.IdleTimeout)
	require.Equal(t, zap.DebugLevel, cfg.Logging.Level.Level())
	require.Equal(t, "server.log", cfg.Logging.Output)
}

func TestLoadConfigPartial(t *testing.T) {
	cfg, err := loadTestConfig(t, "network: {max_connections: 1, idle_timeout: 0s}")
	require.NoError(t, err)
	require.Equal(t, 1, cfg.Network.MaxConnections)
	require.Zero(t, cfg.Network.IdleTimeout)
	require.Equal(t, defaultNetworkAddress, cfg.Network.Address)
	require.Equal(t, defaultNetworkMaxMessageSize, cfg.Network.MaxMessageSize)
	require.Equal(t, defaultLoggingLevel, cfg.Logging.Level.Level())
	require.Equal(t, defaultEngineType, cfg.Engine.Type)
}

func TestLoadConfigFlagsOverride(t *testing.T) {
	cfg, err := loadTestConfig(t, `
engine: {type: unsupported}
network: {address: "localhost:9000", max_connections: 0, max_message_size: 1MB, idle_timeout: 1m}
logging: {level: debug, output: server.log}
`, "-engine_type=in_memory", "-address=localhost:8000", "-max_connections=2",
		"-max_message_size=8KB", "-idle_timeout=3s", "-log_level=warn", "-log_output=cli.log")
	require.NoError(t, err)
	require.Equal(t, "in_memory", cfg.Engine.Type)
	require.Equal(t, "localhost:8000", cfg.Network.Address)
	require.Equal(t, 2, cfg.Network.MaxConnections)
	require.Equal(t, MessageSize(8*KB), cfg.Network.MaxMessageSize)
	require.Equal(t, 3*time.Second, cfg.Network.IdleTimeout)
	require.Equal(t, zap.WarnLevel, cfg.Logging.Level.Level())
	require.Equal(t, "cli.log", cfg.Logging.Output)
}

func TestLoadConfigInvalidYAML(t *testing.T) {
	_, err := loadTestConfig(t, "network: [")
	require.ErrorContains(t, err, "fail to parse config")
}

func TestLoadConfigInvalidValues(t *testing.T) {
	for _, test := range []struct {
		name string
		yaml string
		want string
	}{
		{"unknown engine", "engine: {type: disk}", "engine type"},
		{"zero connections", "network: {max_connections: 0}", "max_connections"},
		{"negative connections", "network: {max_connections: -1}", "max_connections"},
		{"negative timeout", "network: {idle_timeout: -1s}", "idle_timeout"},
		{"invalid timeout", "network: {idle_timeout: later}", "fail to parse config"},
		{"invalid size", "network: {max_message_size: 0KB}", "fail to parse config"},
		{"invalid level", "logging: {level: unknown}", "fail to parse config"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := loadTestConfig(t, test.yaml)
			require.ErrorContains(t, err, test.want)
		})
	}
	t.Run("invalid flag overrides valid YAML", func(t *testing.T) {
		_, err := loadTestConfig(t, "network: {max_connections: 10}", "-max_connections=0")
		require.ErrorContains(t, err, "max_connections")
	})
}
