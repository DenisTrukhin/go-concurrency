package utils

import (
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSemaphoreAcquireRelease(t *testing.T) {
	sem := NewSemaphore(2)
	sem.Acquire()
	sem.Acquire()
	require.Equal(t, 2, sem.count)
	sem.Release()
	require.Equal(t, 1, sem.count)
	sem.Release()
	require.Zero(t, sem.count)
}

func startWaiters(sem *Semaphore, count int) <-chan struct{} {
	acquired := make(chan struct{}, count)
	var started sync.WaitGroup
	started.Add(count)
	for range count {
		go func() {
			started.Done()
			sem.Acquire()
			acquired <- struct{}{}
		}()
	}
	started.Wait()
	return acquired
}

func waitForAcquisition(t *testing.T, acquired <-chan struct{}) {
	t.Helper()
	select {
	case <-acquired:
	case <-time.After(5 * time.Second):
		t.Fatal("waiter did not acquire the released slot")
	}
}

func TestSemaphoreBlocksAtLimit(t *testing.T) {
	sem := NewSemaphore(2)
	sem.Acquire()
	sem.Acquire()

	acquired := startWaiters(sem, 1)
	select {
	case <-acquired:
		t.Fatal("third acquisition succeeded while both slots were held")
	case <-time.After(50 * time.Millisecond):
	}
	sem.Release()
	waitForAcquisition(t, acquired)
	sem.Release()
	sem.Release()
}

func TestSemaphoreReleaseUnblocksWaiting(t *testing.T) {
	sem := NewSemaphore(1)
	sem.Acquire()
	acquired := startWaiters(sem, 2)
	sem.Release()
	waitForAcquisition(t, acquired)
	select {
	case <-acquired:
		t.Fatal("a single release let both waiters through")
	case <-time.After(50 * time.Millisecond):
	}
	sem.Release()
	waitForAcquisition(t, acquired)
	sem.Release()
}

func TestSemaphoreConcurrentLimit(t *testing.T) {
	const limit = 3
	sem := NewSemaphore(limit)
	var mu sync.Mutex
	var active, peak int
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range 100 {
				sem.Acquire()
				mu.Lock()
				active++
				peak = max(peak, active)
				mu.Unlock()

				runtime.Gosched()

				mu.Lock()
				active--
				mu.Unlock()
				sem.Release()
			}
		}()
	}
	close(start)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		require.LessOrEqual(t, peak, limit)
	case <-time.After(5 * time.Second):
		t.Fatal("workers did not finish")
	}
}
