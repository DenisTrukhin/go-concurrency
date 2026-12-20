package utils

import "sync"

type Semaphore struct {
	max   int
	count int
	cond  *sync.Cond
}

func (s *Semaphore) Acquire() {
	s.cond.L.Lock()
	defer s.cond.L.Unlock()

	for s.count >= s.max {
		s.cond.Wait()
	}
	s.count++
}

func (s *Semaphore) Release() {
	s.cond.L.Lock()
	defer s.cond.L.Unlock()

	if s.count <= 0 {
		return
	}
	s.count--
	s.cond.Signal()
}

func NewSemaphore(limit int) *Semaphore {
	return &Semaphore{
		max:  limit,
		cond: sync.NewCond(&sync.Mutex{}),
	}
}
