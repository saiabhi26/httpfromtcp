package request

import (
	"bytes"
	"fmt"
	"httpfromtcp/internal/headers"
	"io"
	"strconv"
)

type parserState string

const (
	StateInit    parserState = "init"
	StateDone    parserState = "done"
	StateHeaders parserState = "headers"
	StateBody    parserState = "body"
	StateErorr   parserState = "error"
)

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type Request struct {
	RequestLine RequestLine
	Headers     *headers.Headers
	Body        []byte
	state       parserState
}

func newRequest() *Request {
	return &Request{
		state:   StateInit,
		Headers: headers.NewHeaders(),
		Body:    []byte{},
	}
}

func (r *Request) done() bool {
	return r.state == StateDone
}

var ERROR_BAD_START_LINE = fmt.Errorf("bad start line")
var INCOMPLETE_START_LINE = fmt.Errorf("start line is incomplete")
var ERROR_UNSUPPORTED_HTTP_VERSION = fmt.Errorf("unsupported http version")
var REQUEST_IN_ERROR_STATE = fmt.Errorf("request is in error state")
var BODY_CONTENT_LENGTH_KEY = "Content-Length"
var BODT_CONTENT_TYPE_KEY = "Content-Type"
var SEPERATOR = []byte("\r\n")

func parseRequestLine(b []byte) (*RequestLine, int, error) {

	idx := bytes.Index(b, SEPERATOR)
	if idx == -1 {
		return nil, 0, nil
	}
	startLine := b[:idx]
	read := idx + len(SEPERATOR)

	parts := bytes.Split(startLine, []byte(" "))
	if len(parts) != 3 {
		return nil, 0, ERROR_BAD_START_LINE
	}

	httpParts := bytes.Split(parts[2], []byte("/"))
	if len(httpParts) != 2 || string(httpParts[0]) != "HTTP" || string(httpParts[1]) != "1.1" {
		return nil, 0, ERROR_BAD_START_LINE
	}

	rl := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(httpParts[1]),
	}

	return rl, read, nil

}

func (r *Request) parse(data []byte) (int, error) {

	read := 0

	for {
		currentData := data[read:]
		if r.state == StateErorr {
			return 0, REQUEST_IN_ERROR_STATE
		} else if r.state == StateInit {

			rl, n, err := parseRequestLine(currentData)
			if err != nil {
				r.state = StateErorr
				return 0, err
			}

			if n == 0 {
				return read, nil
			}

			r.RequestLine = *rl
			read += n
			r.state = StateHeaders
		} else if r.state == StateHeaders {
			n, done, err := r.Headers.Parse(currentData)
			if err != nil {
				r.state = StateErorr
				return 0, err
			}
			read += n
			if done {
				if r.hasbody() {
					r.state = StateBody
					continue
				}
				r.state = StateDone
			}
			return read, nil
		} else if r.state == StateDone {
			return read, nil
		} else if r.state == StateBody {
			bodyLength, err := strconv.Atoi(r.Headers.Get(BODY_CONTENT_LENGTH_KEY))
			if err != nil {
				return read, fmt.Errorf("content length coversion from string to int failed")
			}

			remaining := min(bodyLength-len(r.Body), len(currentData))
			r.Body = append(r.Body, currentData[:remaining]...)
			read += remaining

			if len(r.Body) == bodyLength {
				r.state = StateDone
			}
			return read, nil
		}
	}

}

func (r *Request) hasbody() bool {
	contentLength := r.Headers.Get(BODY_CONTENT_LENGTH_KEY)
	return contentLength != "" && contentLength != "0"
}

func RequestFromReader(reader io.Reader) (*Request, error) {

	request := newRequest()
	buf := make([]byte, 1024)
	bufLen := 0

	for !request.done() {

		n, err := reader.Read(buf[bufLen:])
		if err != nil {
			return nil, err
		}

		bufLen += n
		readN, err := request.parse(buf[:bufLen])
		if err != nil {
			return nil, err
		}
		copy(buf, buf[readN:bufLen])
		bufLen -= readN
	}

	return request, nil

}
