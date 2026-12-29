# HTTP from TCP

A learning project that builds an HTTP/1.1 server from raw TCP connections in Go. It shows how to assemble a request across multiple reads and turn it into a response a browser or `curl` can understand.

## Run the server

With Go 1.27.4 or newer, run this from the repository root:

```sh
go run ./cmd/httpserver
```

In another terminal, try the three demo responses. `-i` shows the status line and headers along with the HTML body.

```sh
curl -i http://localhost:42069/
curl -i http://localhost:42069/yourproblem
curl -i http://localhost:42069/myproblem
```

| Path | Response |
| --- | --- |
| `/` | `200 OK` |
| `/yourproblem` | `400 Bad Request` |
| `/myproblem` | `500 Internal Server Error` |

Open the same URLs in a browser to see the rendered pages. Press Ctrl+C in the server terminal to stop it.

## How it works

- [`internal/request`](internal/request) parses the request line, headers, and body. It keeps partial input between TCP reads and uses `Content-Length` to determine where the body ends.
- [`internal/headers`](internal/headers) parses header fields and provides case-insensitive lookups.
- [`internal/server`](internal/server) accepts connections and passes each parsed request and a response writer to the handler supplied to `Serve`.
- [`cmd/response`](cmd/response) writes the HTTP status line, headers, and body to the connection. The demo handler in [`cmd/httpserver`](cmd/httpserver) chooses what to send for each path.

The demo serves plain HTTP and handles one request per connection. To inspect a parsed request in the terminal, stop the demo server and run `go run ./cmd/tcplistener`. Both commands use port `42069`.

## Tests

```sh
go test ./...
```

The tests simulate short reads to check that request lines, headers, and bodies can arrive in pieces. They also check malformed headers and bodies that end before the declared `Content-Length`.
