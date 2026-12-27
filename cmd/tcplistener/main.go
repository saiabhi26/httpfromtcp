package main

import (
	"fmt"
	"httpfromtcp/internal/request"
	"log"
	"net"
)

// getting request/message data from a file
/*func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string, 1)

	go func() {
		defer f.Close()
		defer close(out)

		str := ""
		for {
			data := make([]byte, 8)
			n, err := f.Read(data)
			if err != nil {
				break
			}
			data = data[:n]
			i := bytes.IndexByte(data, '\n')
			if i != -1 {
				str += string(data[:i])
				data = data[i+1:]
				out <- str
				str = ""
			}
			str += string(data)
		}
		if len(str) != 0 {
			out <- str
		}

	}()

	return out
}*/

/*func getFromFile(filename string) {
	f, err := os.Open("messages.txt")
	if err != nil {
		log.Fatalf("error : %s", err)
	} else {
		lines := getLinesChannel(f)
		for line := range lines {
			fmt.Printf("read: %s\n", line)
		}
	}
}*/

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatalf("error : %s", err)
	}
	defer listener.Close()
	fmt.Println("listening for tcp traffic")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalf("error : %s", err)
		}

		r, err := request.RequestFromReader(conn)
		if err != nil {
			log.Printf("read request: %v", err)
			conn.Close()
			continue
		}

		fmt.Printf("Request line:\n")
		fmt.Printf("Method: %s\n", r.RequestLine.Method)
		fmt.Printf("Target: %s\n", r.RequestLine.RequestTarget)
		fmt.Printf("Version: %s\n", r.RequestLine.HttpVersion)
		fmt.Printf("Headers:\n")
		for key, value := range r.Headers.All() {
			fmt.Printf("%s:%s\n", key, value)
		}
		fmt.Printf("Body:\n")
		fmt.Println(string(r.Body))

		if _, err := fmt.Fprint(conn, "HTTP/1.1 200 OK\r\nContent-Length: 3\r\nContent-Type: text/plain\r\nConnection: close\r\n\r\nOK\n"); err != nil {
			log.Printf("write response: %v", err)
		}
		conn.Close()
	}
}
