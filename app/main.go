package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	fmt.Println("Logs from your program will appear here!")

	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to start connection ", err)
		os.Exit(1)
	}
	defer l.Close()
	fmt.Println("Listeneing on " + l.Addr().String())

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConnection(conn)

	}

}

func handleConnection(conn net.Conn) (err error) {
	defer func() { println("Connection processing finished", conn.RemoteAddr().String()) }()

	reader := bufio.NewScanner(conn)

	for reader.Scan() {
		command := reader.Text()
		println("Connection: ", conn.RemoteAddr().String(), "Command: ", command)
		if command == "PING" {
			fmt.Fprintf(conn, "%s", "+PONG\r\n")
		}
	}

	return
}
