package main

import (
	"bufio"
	"strings"
)

func readLine(r * bufio.Reader) (string, error) {
	line , err := r.ReadString('\n')
	if (err != nil){
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}

func readCommand(r* bufio.Reader)(string , error){
	header , err := readLine(r)
	if (err != nil){
		return nill , err
	}
	if (len(header) == 0 || header[0] != '*'){
		return nil , errors.New("protocol error: expected array")
	}

	count , err != strconv.Atoi(header[1:])
	if (err != nil || count < 1){
		return nil , errors.New("protocol error: invalid array length")
	}

	args := make([]string,0,count)

	for i := 0 ; i < count ; i++{
		lenLine, err := readLine(r)
		if (err != nil){
			return nil , errors.New("protocol error: invalid array length")
		}
		size, err := strconv.Atoi(lenLine[1:])
		if (err != nil || size < 0){
			return nil, errors.New("protocol error: bad bulk length")
		}
		buf := make([]byte, size)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		args = append(args, string(buf[:size]))
	}

	return args, nil

}
