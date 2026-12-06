package network

import (
	"bufio"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/go-concurrency/database/config"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const testTimeout = 5 * time.Second

func testNetwork(limit int, idleTimeout time.Duration) *network {
	var cfg config.Config
	cfg.Network.MaxConnections = limit
	cfg.Network.MaxMessageSize = 4 * config.KB
	cfg.Network.IdleTimeout = idleTimeout
	return NewNetwork(zap.NewNop(), cfg)
}

type testClient struct {
	net.Conn
	reader *bufio.Reader
}

func newTestClient(t *testing.T, conn net.Conn) *testClient {
	t.Helper()
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, conn.SetDeadline(time.Now().Add(testTimeout)))
	return &testClient{Conn: conn, reader: bufio.NewReader(conn)}
}

func (c *testClient) query(t *testing.T, command string) string {
	t.Helper()
	response, err := c.exchange(command)
	require.NoError(t, err)
	return response
}

func (c *testClient) exchange(command string) (string, error) {
	if _, err := io.WriteString(c, command+"\n"); err != nil {
		return "", err
	}
	return c.reader.ReadString('\n')
}

func startHandler(t *testing.T, n *network, conn net.Conn) <-chan struct{} {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		n.handleConnection(conn)
	}()
	t.Cleanup(func() {
		conn.Close()
		waitForHandler(t, done)
	})
	return done
}

func waitForHandler(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(testTimeout):
		t.Fatal("connection handler did not exit")
	}
}

func pipeClient(t *testing.T, n *network) *testClient {
	t.Helper()
	server, client := net.Pipe()
	startHandler(t, n, server)
	return newTestClient(t, client)
}

func TestHandleConnectionSuccess(t *testing.T) {
	client := pipeClient(t, testNetwork(1, 0))
	require.Equal(t, "OK\n", client.query(t, "SET key value"))
}

func TestHandleConnectionQueryError(t *testing.T) {
	client := pipeClient(t, testNetwork(1, 0))
	require.Equal(t, "failed: key is absent\n", client.query(t, "GET missing"))
}

func TestHandleConnectionAfterQueryError(t *testing.T) {
	client := pipeClient(t, testNetwork(1, 0))
	require.Equal(t, "failed: fail to compute: fail to parse command: invalid query\n", client.query(t, "GET"))
	require.Equal(t, "OK\n", client.query(t, "SET key value"))
}

func TestHandleConnectionMultipleQueries(t *testing.T) {
	client := pipeClient(t, testNetwork(1, 0))
	_, err := io.WriteString(client, "SET key ")
	require.NoError(t, err)
	_, err = io.WriteString(client, "value\nGET key\nDEL key\n")
	require.NoError(t, err)
	for _, want := range []string{"OK\n", "value\n", "OK\n"} {
		response, err := client.reader.ReadString('\n')
		require.NoError(t, err)
		require.Equal(t, want, response)
	}
}

func TestHandleConnectionClientDisconnect(t *testing.T) {
	n := testNetwork(1, 0)
	server, client := net.Pipe()
	done := startHandler(t, n, server)
	c := newTestClient(t, client)
	_, err := io.WriteString(c, "SET key value")
	require.NoError(t, err)
	require.NoError(t, c.Close())
	waitForHandler(t, done)

	_, err = n.db.ProcessQuery("GET key")
	require.EqualError(t, err, "key is absent")
}

func TestHandleConnectionIdleTimeout(t *testing.T) {
	const timeout = 50 * time.Millisecond
	start := time.Now()
	client := pipeClient(t, testNetwork(1, timeout))
	_, err := client.reader.ReadByte()
	require.ErrorIs(t, err, io.EOF)
	require.GreaterOrEqual(t, time.Since(start), timeout)
}

type deadlineConn struct {
	net.Conn
	deadlines []time.Time
}

func (c *deadlineConn) SetReadDeadline(deadline time.Time) error {
	c.deadlines = append(c.deadlines, deadline)
	return c.Conn.SetReadDeadline(deadline)
}

func TestHandleConnectionDeadlineReset(t *testing.T) {
	// Observe the deadlines directly so the test doesn't need to sleep between queries.
	const timeout = time.Minute
	server, client := net.Pipe()
	conn := &deadlineConn{Conn: server}
	done := startHandler(t, testNetwork(1, timeout), conn)
	c := newTestClient(t, client)
	_, err := io.WriteString(c, "SET key ")
	require.NoError(t, err)
	before := time.Now()
	require.Equal(t, "OK\n", c.query(t, "value"))
	require.Equal(t, "value\n", c.query(t, "GET key"))
	require.NoError(t, c.Close())
	waitForHandler(t, done)

	require.Len(t, conn.deadlines, 3)
	require.True(t, conn.deadlines[1].After(conn.deadlines[0]))
	require.False(t, conn.deadlines[1].Before(before.Add(timeout)))
	require.True(t, conn.deadlines[2].After(conn.deadlines[1]))
}

func TestHandleConnectionMaxMessageSize(t *testing.T) {
	for _, test := range []struct {
		name        string
		limit, size int
	}{
		{"below limit", 32, 31},
		{"at limit", 32, 32},
		{"above limit", 32, 33},
		{"small buffer at limit", 10, 10},
		{"small buffer above limit", 10, 11},
	} {
		t.Run(test.name, func(t *testing.T) {
			n := testNetwork(1, 0)
			n.maxMessageSize = test.limit
			client := pipeClient(t, n)
			// The terminating newline counts towards the limit.
			value := strings.Repeat("x", test.size-len("SET k \n"))
			if test.size <= test.limit {
				require.Equal(t, "OK\n", client.query(t, "SET k "+value))
				return
			}

			// A full reader may close the pipe before consuming the newline.
			written, err := io.WriteString(client, "SET k "+value+"\n")
			if err != nil {
				require.ErrorIs(t, err, io.ErrClosedPipe)
			}
			require.GreaterOrEqual(t, written, test.limit)
			_, err = client.reader.ReadByte()
			require.ErrorIs(t, err, io.EOF)
			_, err = n.db.ProcessQuery("GET k")
			require.EqualError(t, err, "key is absent")
		})
	}
}
