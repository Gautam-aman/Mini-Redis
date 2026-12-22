package main

import (
	"fmt"
	"net"
)

func main(){

	listerner , err := net.Listen("tcp", ":6379")
	if (err != nil){
		panic(err)
	}

	fmt.Println("Server is running on port 6379")

	for{
		conn , err := listerner.Accept()
		if err != nil {
			fmt.Println("accept error:", err)
			continue
		}

		fmt.Println("client connected:", conn.RemoteAddr())
		conn.Close()
	}

}