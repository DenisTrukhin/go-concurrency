package compute

import (
	"errors"
	"fmt"
	"strings"

	dbquery "github.com/go-concurrency/database/query"
)

type Parser interface {
	Parse(string) (*dbquery.Request, error)
}

type parser struct{}

func (p *parser) Parse(query string) (*dbquery.Request, error) {
	fields := strings.Fields(query)
	if len(fields) == 0 {
		return nil, errors.New("invalid query")
	}
	command := fields[0]
	switch command {
	case dbquery.Get, dbquery.Del:
		if len(fields) != dbquery.GetDelQueryLen {
			return nil, errors.New("invalid query")
		}
		return &dbquery.Request{Command: command, Key: fields[1]}, nil
	case dbquery.Set:
		if len(fields) != dbquery.SetQueryLen {
			return nil, errors.New("invalid query")
		}
		return &dbquery.Request{Command: command, Key: fields[1], Value: fields[2]}, nil
	default:
		return nil, fmt.Errorf("unknown command `%v`", command)
	}
}

func NewParser() *parser {
	return &parser{}
}
