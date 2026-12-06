package storage

import (
	"errors"
	"sync"
)

type Engine interface {
	Get(string) (string, error)
	Set(string, string) error
	Delete(string) error
}

type engine struct {
	storage map[string]string
	mu      sync.RWMutex
}

func (e *engine) Get(key string) (string, error) {
	e.mu.RLock()
	value, ok := e.storage[key]
	e.mu.RUnlock()
	if !ok {
		return "", errors.New("key is absent")
	}
	return value, nil
}

func (e *engine) Set(key, value string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, ok := e.storage[key]; ok {
		return errors.New("key already stored")
	}
	e.storage[key] = value
	return nil
}

func (e *engine) Delete(key string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, ok := e.storage[key]; !ok {
		return errors.New("key not found")
	}
	delete(e.storage, key)
	return nil
}

func NewEngine() *engine {
	return &engine{storage: make(map[string]string)}
}
