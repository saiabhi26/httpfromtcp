package main

import (
	"httpfromtcp/cmd/response"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/server"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
)

const port = 42069

func _400Response() []byte {
	return []byte(`<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`)
}

func _500Response() []byte {
	return []byte(`<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`)
}

func _200Response() []byte {
	return []byte(`<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`)
}

func main() {
	s, err := server.Serve(port, func(w *response.Writer, req *request.Request) {

		h := response.SetDefaultHeaders(0)
		body := _200Response()
		status := response.StatusOk

		if req.RequestLine.RequestTarget == "/yourproblem" {
			body = _400Response()
			status = response.StatusBadRequest
		} else if req.RequestLine.RequestTarget == "/myproblem" {
			body = _500Response()
			status = response.StatusInternalServerError
		}

		w.WriteStatusLine(status)
		h.Replace(request.BODY_CONTENT_LENGTH_KEY, strconv.Itoa(len(body)))
		h.Replace(request.BODT_CONTENT_TYPE_KEY, "text/html")
		w.WriteHeaders(h)
		w.WriteBody(body)

	})
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer s.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
