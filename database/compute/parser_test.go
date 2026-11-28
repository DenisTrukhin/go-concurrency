package compute

import (
	"testing"

	"github.com/go-concurrency/database/query"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParserValid(t *testing.T) {
	parser := NewParser()
	value := "asd"
	for _, test := range []struct {
		name    string
		query   string
		request *query.Request
	}{
		{"get valid", "GET qwe", &query.Request{Command: query.Get, Key: "qwe"}},
		{"set valid", "SET qwe asd", &query.Request{Command: query.Set, Key: "qwe", Value: &value}},
		{"del valid", "DEL qwe", &query.Request{Command: query.Del, Key: "qwe"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			request, err := parser.Parse(test.query)

			assert.Equal(t, test.request, request)
			assert.Nil(t, err)
		})
	}
}

func TestParserInvalid(t *testing.T) {
	parser := NewParser()
	for _, test := range []struct {
		name    string
		query   string
		request *query.Request
		err     string
	}{
		{"empty query", "", nil, "invalid query"},
		{"unknown command", "QWE", nil, "unknown command `QWE`"},
		{"get missing argument", "GET", nil, "invalid query"},
		{"set missing argument", "SET", nil, "invalid query"},
		{"del missing argument", "DEL", nil, "invalid query"},
		{"get extra argument", "GET qwe asd", nil, "invalid query"},
		{"set extra argument", "GET qwe asd zxc", nil, "invalid query"},
		{"del extra argument", "DEL qwe asd", nil, "invalid query"},
		{"get case not match", "get qwe", nil, "unknown command `get`"},
		{"set case not match", "set qwe asd", nil, "unknown command `set`"},
		{"del case not match", "del qwe", nil, "unknown command `del`"},
	} {
		t.Run(test.name, func(t *testing.T) {
			request, err := parser.Parse(test.query)

			assert.Nil(t, request)
			require.EqualError(t, err, test.err)
		})
	}
}
