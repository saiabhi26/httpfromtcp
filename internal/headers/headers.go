package headers

import (
	"bytes"
	"fmt"
	"iter"
	"maps"
	"strings"
)

type Headers struct {
	headers map[string]string
}

func NewHeaders() *Headers {
	return &Headers{
		headers: map[string]string{},
	}
}

func (h *Headers) Get(key string) string {
	return h.headers[strings.ToLower(key)]
}

func (h *Headers) Set(key string, value string) error {
	if !isValidFieldName(key) {
		return fmt.Errorf("invalid header field name %q", key)
	}
	key = strings.ToLower(key)
	currentValue := h.Get(key)
	if currentValue != "" {
		h.headers[key] = fmt.Sprintf("%s,%s", currentValue, value)
	} else {
		h.headers[key] = value
	}
	return nil
}

func (h *Headers) Replace(key string, value string) error {
	if !isValidFieldName(key) {
		return fmt.Errorf("invalid header field name %q", key)
	}
	key = strings.ToLower(key)
	h.headers[key] = value

	return nil
}

func (h *Headers) All() iter.Seq2[string, string] {
	return maps.All(h.headers)
}

func isValidFieldName(key string) bool {
	const specialCharacters = "!#$%&'*+-.^_`|~"
	if len(key) == 0 {
		return false
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		switch {
		case 'A' <= c && c <= 'Z', 'a' <= c && c <= 'z', '0' <= c && c <= '9':
		case strings.IndexByte(specialCharacters, c) >= 0:
		default:
			return false
		}
	}
	return true
}

var CLRF = []byte("\r\n")

func parseHeader(fieldLine []byte) (string, string, error) {

	parts := bytes.SplitN(fieldLine, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid field line: missing colon")
	}
	key := parts[0]
	if !isValidFieldName(string(key)) {
		return "", "", fmt.Errorf("invalid field line: field name has invalid characters")
	}
	value := bytes.TrimSpace(parts[1])

	return string(key), string(value), nil
}

func (h *Headers) Parse(data []byte) (int, bool, error) {

	read := 0
	done := false

	for {
		remaining := data[read:]
		idx := bytes.Index(remaining, CLRF)
		if idx == -1 {
			break
		}

		if idx == 0 {
			read += len(CLRF)
			done = true
			break
		}

		key, value, err := parseHeader(remaining[:idx])
		if err != nil {
			return 0, false, fmt.Errorf("error: %s\n", err)
		}

		err = h.Set(key, value)
		if err != nil {
			return 0, false, err
		}
		read += idx + len(CLRF)
	}

	return read, done, nil
}
