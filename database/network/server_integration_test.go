package network

import (
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/go-concurrency/database"
	"github.com/stretchr/testify/require"
)

func startServer(t *testing.T, limit int, idleTimeout time.Duration) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	db := database.NewDatabase()
	n := testNetwork(limit, idleTimeout, func(request string) string {
		result, err := db.ProcessQuery(request)
		if err != nil {
			return "failed: " + err.Error()
		}
		return result
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		n.serve(listener)
	}()
	t.Cleanup(func() {
		require.NoError(t, listener.Close())
		select {
		case <-done:
		case <-time.After(testTimeout):
			t.Fatal("server did not stop")
		}
	})
	return listener.Addr().String()
}

func dialClient(t *testing.T, address string) *testClient {
	t.Helper()
	conn, err := net.DialTimeout("tcp", address, testTimeout)
	require.NoError(t, err)
	return newTestClient(t, conn)
}

func TestServerCRUD(t *testing.T) {
	client := dialClient(t, startServer(t, 1, 0))
	require.Equal(t, "OK\n", client.query(t, "SET key value"))
	require.Equal(t, "value\n", client.query(t, "GET key"))
	require.Equal(t, "OK\n", client.query(t, "DEL key"))
	require.Equal(t, "failed: key is absent\n", client.query(t, "GET key"))
}

func TestServerAfterQueryError(t *testing.T) {
	client := dialClient(t, startServer(t, 1, 0))
	require.Equal(t, "failed: key is absent\n", client.query(t, "GET missing"))
	require.Equal(t, "failed: fail to compute: fail to parse command: invalid query\n", client.query(t, "GET"))
	require.Equal(t, "OK\n", client.query(t, "SET key value"))
}

func TestServerSharedDatabase(t *testing.T) {
	address := startServer(t, 2, 0)
	writer := dialClient(t, address)
	reader := dialClient(t, address)
	require.Equal(t, "OK\n", writer.query(t, "SET key value"))
	require.Equal(t, "value\n", reader.query(t, "GET key"))
}

func concurrentQueries(t *testing.T, clients []*testClient, command func(int) string) []string {
	t.Helper()
	start := make(chan struct{})
	var wg sync.WaitGroup
	responses := make([]string, len(clients))
	errs := make([]error, len(clients))
	for i, client := range clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			responses[i], errs[i] = client.exchange(command(i))
		}()
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		require.NoError(t, err, "client %d", i)
	}
	return responses
}

func startClients(t *testing.T, count int) []*testClient {
	t.Helper()
	clients := make([]*testClient, count)
	address := startServer(t, count, 0)
	for i := range clients {
		clients[i] = dialClient(t, address)
	}
	return clients
}

func TestServerConcurrentClients(t *testing.T) {
	clients := startClients(t, 12)
	writes := concurrentQueries(t, clients, func(i int) string {
		return fmt.Sprintf("SET key%d value%d", i, i)
	})
	reads := concurrentQueries(t, clients, func(i int) string {
		return fmt.Sprintf("GET key%d", i)
	})
	for i := range clients {
		require.Equal(t, "OK\n", writes[i])
		require.Equal(t, fmt.Sprintf("value%d\n", i), reads[i])
	}
}

func TestServerConcurrentSetSameKey(t *testing.T) {
	clients := startClients(t, 12)
	responses := concurrentQueries(t, clients, func(i int) string {
		return fmt.Sprintf("SET key value%d", i)
	})
	winner := -1
	for i, response := range responses {
		if response == "OK\n" {
			require.Equal(t, -1, winner, "multiple SET commands succeeded")
			winner = i
		} else {
			require.Equal(t, "failed: key already stored\n", response)
		}
	}
	require.NotEqual(t, -1, winner)
	require.Equal(t, fmt.Sprintf("value%d\n", winner), clients[0].query(t, "GET key"))
}

func TestServerMaxConnections(t *testing.T) {
	address := startServer(t, 2, 0)
	first := dialClient(t, address)
	second := dialClient(t, address)
	require.Equal(t, "OK\n", first.query(t, "SET a first"))
	require.Equal(t, "OK\n", second.query(t, "SET b second"))

	// TCP accepts the connection before the handler acquires a slot.
	waiting := dialClient(t, address)
	_, err := io.WriteString(waiting, "SET c third\n")
	require.NoError(t, err)
	require.NoError(t, waiting.SetReadDeadline(time.Now().Add(100*time.Millisecond)))
	_, err = waiting.reader.ReadByte()
	require.ErrorIs(t, err, os.ErrDeadlineExceeded)
	require.Equal(t, "failed: key is absent\n", second.query(t, "GET c"))

	require.NoError(t, first.Close())
	require.NoError(t, waiting.SetReadDeadline(time.Now().Add(testTimeout)))
	response, err := waiting.reader.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "OK\n", response)
	require.Equal(t, "third\n", second.query(t, "GET c"))
}

func TestServerReleaseConnection(t *testing.T) {
	for _, test := range []struct {
		name    string
		timeout time.Duration
	}{
		{"client disconnect", 0},
		{"idle timeout", 100 * time.Millisecond},
	} {
		t.Run(test.name, func(t *testing.T) {
			address := startServer(t, 1, test.timeout)
			first := dialClient(t, address)
			require.Equal(t, "OK\n", first.query(t, "SET key value"))
			if test.timeout == 0 {
				require.NoError(t, first.Close())
			} else {
				_, err := first.reader.ReadByte()
				require.ErrorIs(t, err, io.EOF)
			}
			next := dialClient(t, address)
			require.Equal(t, "value\n", next.query(t, "GET key"))
		})
	}
}
