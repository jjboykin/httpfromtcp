package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {

	address, err := net.ResolveUDPAddr("udp", ":42069")
	if err != nil {
		log.Fatalf("Error resolving server address: %v", err)
	}

	conn, err := net.DialUDP("udp", nil, address)
	if err != nil {
		log.Fatalf("Failed to dial UDP: %v", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)

	for {

		fmt.Print("> ")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
		}

		trimmedInput := strings.TrimSpace(input)
		bytes, err := conn.Write([]byte(trimmedInput))
		if err != nil {
			fmt.Println("Error writing to connection:", err)
		}
		fmt.Printf("%d bytes written to connection.\n", bytes)
	}
}
