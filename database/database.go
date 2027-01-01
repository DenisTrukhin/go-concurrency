package database

import (
	"fmt"

	appcompute "github.com/go-concurrency/database/compute"
	appstorage "github.com/go-concurrency/database/storage"
)

type Database interface {
	ProcessQuery(string) (string, error)
}

type database struct {
	compute appcompute.Compute
	storage appstorage.Storage
}

func (db *database) ProcessQuery(query string) (string, error) {
	request, err := db.compute.Compute(query)
	if err != nil {
		return "", fmt.Errorf("fail to compute: %w", err)
	}
	return db.storage.Store(request)
}

func NewDatabase() *database {
	return &database{
		compute: appcompute.NewCompute(),
		storage: appstorage.NewStorage(),
	}
}
