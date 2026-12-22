package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
)

func main() {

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

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		args, err := readCommand(reader)
		if err != nil {
			if err != io.EOF {
				fmt.Println("read error:", err)
			}
			return
		}

		if strings.ToUpper(args[0]) == "PING" {
			writeSimple(writer, "PONG")
		} else {
			writeError(writer, "ERR unknown command '"+args[0]+"'")
		}
		writer.Flush()
	}
}

