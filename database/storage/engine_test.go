package storage

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEngineGetAbsent(t *testing.T) {
	engine := NewEngine()

	for _, test := range []struct {
		name    string
		storage map[string]string
	}{
		{"empty storage", map[string]string{}},
		{"key absent", map[string]string{"asd": "zxc"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine.storage = test.storage
			value, err := engine.Get("qwe")

			assert.Equal(t, "", value)
			require.EqualError(t, err, "key is absent")
		})
	}
}

func TestEngineAlreadyStored(t *testing.T) {
	engine := NewEngine()
	engine.storage = map[string]string{"qwe": "asd"}

	err := engine.Set("qwe", "zxc")

	require.EqualError(t, err, "key already stored")
}

func TestEngineDeleteNotFound(t *testing.T) {
	engine := NewEngine()

	for _, test := range []struct {
		name    string
		storage map[string]string
	}{
		{"empty storage", map[string]string{}},
		{"key not found", map[string]string{"asd": "zxc"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine.storage = test.storage
			err := engine.Delete("qwe")

			require.EqualError(t, err, "key not found")
		})
	}
}

func TestEngineValid(t *testing.T) {
	engine := NewEngine()

	err := engine.Set("qwe", "asd")

	assert.Nil(t, err)
	require.Equal(t, map[string]string{"qwe": "asd"}, engine.storage)

	value, err := engine.Get("qwe")

	assert.Nil(t, err)
	require.Equal(t, map[string]string{"qwe": "asd"}, engine.storage)
	require.Equal(t, "asd", value)

	err = engine.Delete("qwe")
	assert.Nil(t, err)
	require.Equal(t, map[string]string{}, engine.storage)
}
