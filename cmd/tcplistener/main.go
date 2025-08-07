package main

import (
	"fmt"
	"log"
	"net"

	"github.com/jjboykin/httpfromtcp/internal/request"
)

func main() {

	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatalf("Error listening: %v", err)
	}
	defer listener.Close() // Ensure the listener is closed when main exits.

	for {
		// Accept a new connection. This call blocks until a connection is available.
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue // Continue to the next iteration to accept other connections.
		}
		fmt.Printf("Connection accepted...\n")

		r, err := request.RequestFromReader(conn)
		if err != nil {
			log.Printf("Error parsing request from connection: %v", err)
			continue // Continue to the next iteration to accept other connections.
		}
		// Print out the RequestLine in this format (with the dynamic data of course)
		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", r.RequestLine.Method)
		fmt.Printf("- Target: %s\n", r.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", r.RequestLine.HttpVersion)

		/*
			for line := range readHTTPListener(conn) {

				fmt.Println(line)
			}
		*/
	}
}

/*
func getLinesChannel(conn net.Conn) <-chan string {
	ch := make(chan string)
	go func() {
		defer conn.Close()
		defer close(ch)

		var currentLine string

		for {
			buffer := make([]byte, 8)
			i, err := conn.Read(buffer)
			if err != nil {
				if err == io.EOF {
					break
				}
				fmt.Println("Error reading file:", err)
				break
			}
			if i == 0 {
				break
			}
			parts := strings.Split(string(buffer[:i]), "\n")
			for j, part := range parts {
				currentLine += part
				if j < len(parts)-1 {
					ch <- currentLine
					currentLine = ""
				}
			}
		}

		if currentLine != "" {
			ch <- currentLine
		}
	}()

	fmt.Printf("Connection closed.\n")
	return ch
}
*/
