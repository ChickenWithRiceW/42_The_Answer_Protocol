package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	var port = ":8081"
	listener, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Printf("Listen Error: %v\n", err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Printf("Server running on %s\n", port)
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Accept error: %v\n", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	// Loging
	fmt.Printf("[%v] [%v] Connected\n", time.Now(), conn.RemoteAddr())

	fmt.Fprintf(conn, "OK hello proto=1\n")
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Client disconnected: %v\n", err)
			return
		}
		fmt.Fprintf(conn, "Echo: %s", message)
	}
}
