package compute

import (
	"fmt"

	dbquery "github.com/go-concurrency/database/query"
)

type Compute interface {
	Compute(string) (*dbquery.Request, error)
}

type compute struct {
	parser Parser
}

func (c *compute) Compute(query string) (*dbquery.Request, error) {
	r, err := c.parser.Parse(query)
	if err != nil {
		return nil, fmt.Errorf("fail to parse command: %w", err)
	}
	return r, nil
}

func NewCompute() *compute {
	return &compute{parser: NewParser()}
}
