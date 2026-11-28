package storage

import "errors"

type Engine interface {
	Get(string) (string, error)
	Set(string, string) error
	Delete(string) error
}

type engine struct {
	storage map[string]string
}

func (e *engine) Get(key string) (string, error) {
	value, ok := e.storage[key]
	if !ok {
		return "", errors.New("key is absent")
	}
	return value, nil
}

func (e *engine) Set(key, value string) error {
	if _, ok := e.storage[key]; ok {
		return errors.New("key already stored")
	}
	e.storage[key] = value
	return nil
}

func (e *engine) Delete(key string) error {
	if _, ok := e.storage[key]; !ok {
		return errors.New("key not found")
	}
	delete(e.storage, key)
	return nil
}

func NewEngine() *engine {
	return &engine{storage: make(map[string]string)}
}
