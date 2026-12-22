package main

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	line, ok := strings.CutSuffix(line, "\r\n")
	if !ok {
		return "", errors.New("protocol error: expected CRLF")
	}
	return line, nil
}

func readCommand(r *bufio.Reader) ([]string, error) {
	header, err := readLine(r)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(header, "*") {
		return nil, errors.New("protocol error: expected array")
	}
	count, err := strconv.Atoi(header[1:])
	if err != nil || count < 1 {
		return nil, errors.New("protocol error: invalid array length")
	}

	// Allocate as data arrives instead of trusting client-supplied lengths.
	var args []string
	for range count {
		lenLine, err := readLine(r)
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(lenLine, "$") {
			return nil, errors.New("protocol error: expected bulk string")
		}
		size, err := strconv.Atoi(lenLine[1:])
		if err != nil || size < 0 {
			return nil, errors.New("protocol error: bad bulk length")
		}
		var arg strings.Builder
		if _, err := io.CopyN(&arg, r, int64(size)); err != nil {
			return nil, err
		}
		var end [2]byte
		if _, err := io.ReadFull(r, end[:]); err != nil {
			return nil, err
		}
		if string(end[:]) != "\r\n" {
			return nil, errors.New("protocol error: expected CRLF after bulk string")
		}
		args = append(args, arg.String())
	}
	return args, nil
}
