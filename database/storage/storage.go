package storage

import (
	"fmt"

	dbquery "github.com/go-concurrency/database/query"
)

type Storage interface {
	Store(*dbquery.Request) (string, error)
}

type storage struct {
	engine Engine
}

func (s *storage) executeMutable(run func() error) (string, error) {
	if err := run(); err != nil {
		return "", err
	}
	return "OK", nil
}

func (s *storage) Store(request *dbquery.Request) (string, error) {
	switch request.Command {
	case dbquery.Get:
		return s.engine.Get(request.Key)
	case dbquery.Set:
		return s.executeMutable(func() error {
			return s.engine.Set(request.Key, *request.Value)
		})
	case dbquery.Del:
		return s.executeMutable(func() error {
			return s.engine.Delete(request.Key)
		})
	default:
		return "", fmt.Errorf("unknown command `%v`", request.Command)
	}
}

func NewStorage() *storage {
	return &storage{engine: NewEngine()}
}
