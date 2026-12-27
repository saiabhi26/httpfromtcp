package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test: Valid single header
func TestHeaderParsing(t *testing.T) {
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers.Get("Host"))
	assert.Equal(t, 25, n)
	assert.True(t, done)

	// Test: Multiple field lines without a terminating blank line
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nAccept: */*\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", headers.Get("Host"))
	assert.Equal(t, "*/*", headers.Get("Accept"))
	assert.Equal(t, 36, n)
	assert.False(t, done)

	// Test: Multiple field lines with a terminating blank line
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nAccept: */*\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", headers.Get("Host"))
	assert.Equal(t, "*/*", headers.Get("Accept"))
	assert.Equal(t, 38, n)
	assert.True(t, done)

	// Test: Multiple field lines with the same field name
	headers = NewHeaders()
	data = []byte("Accept: text/plain\r\naccept: text/html\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "text/plain,text/html", headers.Get("Accept"))
	assert.Equal(t, 41, n)
	assert.True(t, done)

	// Test: Invalid spacing before the field name
	headers = NewHeaders()
	data = []byte("       Host: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Invalid spacing before the colon
	headers = NewHeaders()
	data = []byte("Host : localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
}

func TestHeaderFieldNames(t *testing.T) {
	headers := NewHeaders()
	key := "Az09!#$%&'*+-.^_`|~"
	require.NoError(t, headers.Set(key, "value"))
	assert.Equal(t, "value", headers.Get(key))
	require.NoError(t, headers.Set("X", "value"))
	assert.Equal(t, "value", headers.Get("x"))

	for _, invalidKey := range []string{"", "Bad Name", "Bad\tName", "Bad:Name", "Bad/Name", "Café"} {
		err := headers.Set(invalidKey, "value")
		assert.Error(t, err, "field name %q", invalidKey)
		assert.Empty(t, headers.Get(invalidKey))
	}

	n, done, err := headers.Parse([]byte(": value\r\n\r\n"))
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
}
