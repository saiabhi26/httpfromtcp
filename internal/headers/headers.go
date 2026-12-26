package headers

import (
	"bytes"
	"fmt"
)

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

var CLRF = []byte("\r\n")

func parseHeader(fieldLine []byte) (string, string, error) {

	parts := bytes.SplitN(fieldLine, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid field line")
	}
	key := parts[0]
	value := bytes.TrimSpace(parts[1])

	if bytes.HasSuffix(key, []byte(" ")) || bytes.HasPrefix(key, []byte(" ")) {
		return "", "", fmt.Errorf("invalid field line, key in key-value pair has trailing or leading whitespaces")
	}

	return string(key), string(value), nil
}

func (h Headers) Parse(data []byte) (int, bool, error) {

	read := 0
	done := false

	for {
		remaining := data[read:]
		idx := bytes.Index(remaining, CLRF)
		if idx == -1 {
			break
		}

		if idx == 0 {
			done = true
			break
		}

		key, value, err := parseHeader(remaining[:idx])
		if err != nil {
			return 0, false, fmt.Errorf("error: %s\n", err)
		}

		read += idx + len(CLRF)
		h[key] = value
	}

	return read, done, nil
}
