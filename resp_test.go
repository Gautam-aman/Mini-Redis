package main

import (
	"bufio"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func TestPipelinedCommands(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()
	if err := client.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	go handleConnection(server)
	requests := "*1\r\n$4\r\nping\r\n" +
		"*2\r\n$4\r\nPING\r\n$4\r\na\r\nb\r\n" +
		"*2\r\n$4\r\nPING\r\n$0\r\n\r\n" +
		"*1\r\n$3\r\nXYZ\r\n"
	if _, err := io.WriteString(client, requests); err != nil {
		t.Fatal(err)
	}
	want := "+PONG\r\n$4\r\na\r\nb\r\n$0\r\n\r\n-ERR unknown command\r\n"
	got := make([]byte, len(want))
	if _, err := io.ReadFull(client, got); err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMalformedCommands(t *testing.T) {
	for _, input := range []string{
		"*0\r\n", "*1\r\n\r\n", "*1\r\n:1\r\na\r\n",
		"*1\r\n$-1\r\n", "*1\r\n$3\r\na", "*1\r\n$1\r\naXX",
		"*1\n$1\r\na\r\n",
	} {
		if _, err := readCommand(bufio.NewReader(strings.NewReader(input))); err == nil {
			t.Errorf("accepted malformed command %q", input)
		}
	}
}
