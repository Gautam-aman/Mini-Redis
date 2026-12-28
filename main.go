package main

import (
	"bufio"
	"io"
	"net"
	"strings"
	"fmt"
)

func main() {

	store := NewStore()

	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		panic(err)
	}

	fmt.Println("Server is running on port 6379")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("accept error:", err)
			continue
		}

		go handleConnection(conn, store)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		args, err := readCommand(reader)
		if err != nil {
			fmt.Println("client stopped:", err)
			return
		}

		handleCommand(args, store, writer)
		writer.Flush()
	}
}

