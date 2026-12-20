package config

import (
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMessageSizeUnmarshalValid(t *testing.T) {
	for _, test := range []struct {
		text string
		want MessageSize
	}{
		{"1B", 1},
		{"4KB", 4096},
		{"2MB", 2 << 20},
		{"1GB", 1 << 30},
		{strconv.Itoa(math.MaxInt/KB) + "KB", math.MaxInt / KB * KB},
	} {
		t.Run(test.text, func(t *testing.T) {
			var size MessageSize
			require.NoError(t, size.UnmarshalText([]byte(test.text)))
			require.Equal(t, test.want, size)
		})
	}
}

func TestMessageSizeUnmarshalInvalid(t *testing.T) {
	for _, text := range []string{
		"", "0B", "-1KB", "1.5MB", "abc", "KB", "4TB", "4", "4kb",
		strconv.Itoa(math.MaxInt/KB+1) + "KB",
	} {
		t.Run(strconv.Quote(text), func(t *testing.T) {
			var size MessageSize
			require.Error(t, size.UnmarshalText([]byte(text)))
		})
	}
}

func TestMessageSizeMarshalValid(t *testing.T) {
	for _, test := range []struct {
		size MessageSize
		want string
	}{
		{1, "1B"},
		{1536, "1536B"},
		{4096, "4KB"},
		{2 << 20, "2MB"},
		{1 << 30, "1GB"},
	} {
		t.Run(test.want, func(t *testing.T) {
			text, err := test.size.MarshalText()
			require.NoError(t, err)
			require.Equal(t, test.want, string(text))
		})
	}
}

func TestMessageSizeMarshalInvalid(t *testing.T) {
	for _, size := range []MessageSize{0, -1} {
		_, err := size.MarshalText()
		require.Error(t, err, "size %d", size)
	}
}

func TestMessageSizeRoundTrip(t *testing.T) {
	for _, size := range []MessageSize{1, KB - 1, KB, KB + 1, MB, GB, math.MaxInt} {
		text, err := size.MarshalText()
		require.NoError(t, err)

		var decoded MessageSize
		require.NoError(t, decoded.UnmarshalText(text))
		require.Equal(t, size, decoded)
	}
}
