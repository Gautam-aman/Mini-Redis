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

		if err := writeReply(writer, args); err != nil {
			return
		}
		if err := writer.Flush(); err != nil {
			return
		}
	}
}

func writeReply(w *bufio.Writer, args []string) error {
	if !strings.EqualFold(args[0], "PING") {
		_, err := w.WriteString("-ERR unknown command\r\n")
		return err
	}
	switch len(args) {
	case 1:
		_, err := w.WriteString("+PONG\r\n")
		return err
	case 2:
		_, err := fmt.Fprintf(w, "$%d\r\n%s\r\n", len(args[1]), args[1])
		return err
	default:
		_, err := w.WriteString("-ERR wrong number of arguments for 'ping' command\r\n")
		return err
	}
}
