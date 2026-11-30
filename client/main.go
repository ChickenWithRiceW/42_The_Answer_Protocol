package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	// Default paramenter
	ip := "localhost"
	port := "8081"

	args := os.Args[1:]
	if len(args) > 0 {
		ip = args[0]
		if len(args) == 2 {
			port = args[1]
		}
	}

	conn, err := net.Dial("tcp", ip+":"+port)
	if err != nil {
		fmt.Printf("Connect error: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	serverReader := bufio.NewReader(conn)

	if !checkProtocolVersion(serverReader) {
		os.Exit(1)
	}

	go serverListen(serverReader)

	stdin := bufio.NewReader(os.Stdin)
	for {
		text, err := stdin.ReadString('\n')
		if err != nil {
			return
		}
		fmt.Fprint(conn, text)
	}
}

func checkProtocolVersion(r *bufio.Reader) bool {
	line, err := r.ReadString('\n')
	if err != nil {
		fmt.Printf("Server error: %v\n", err)
		return false
	}
	fmt.Printf("S: %s", line)
	if !strings.Contains(line, "proto=1") {
		fmt.Println("Unsupported server. proto=1 needed.")
		return false
	}
	return true
}

func serverListen(r *bufio.Reader) {
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			fmt.Printf("Server error: %v\n", err)
			return
		}
		fmt.Printf("S: %s", line)
	}
}
