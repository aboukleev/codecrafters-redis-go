package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	address := ""
	port, ok := os.LookupEnv("REDIS_PORT")
	if !ok {
		address = "0.0.0.0:6379"
	} else {
		address = "127.0.0.1:" + port
	}

	l, err := net.Listen("tcp", address)
	if err != nil {
		println("Failed to start connection ", err)
		os.Exit(1)
	}
	defer l.Close()
	fmt.Println("Listening on ", l.Addr().String())

	for {
		conn, err := l.Accept()
		if err != nil {
			println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConnection(conn)

	}

}

func handleConnection(conn net.Conn) error {
	fmt.Println("Connection opened", conn.RemoteAddr().String())

	defer func() {
		conn.Close()
		println("Connection closed: ", conn.RemoteAddr().String())
	}()

	reader := bufio.NewReader(conn)

	for {
		args, err := parseRequest(reader)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Bad args: %v\n", err)
			err := marshalError(err, conn)
			if err != nil {
				break
			}
			continue
		}

		fmt.Printf("Args: %v\n", args)

		err = handleCommand(args, conn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error processing command: %v\n", err)
			err := marshalError(err, conn)
			if err != nil {
				break
			}
			continue
		}
	}

	return nil
}

func handleCommand(args []string, conn net.Conn) error {
	cmd := strings.ToUpper(args[0])

	switch cmd {
	//single_value
	case "SET":
		return handleSet(args[1:], conn)
	case "GET":
		return handleGet(args[1:], conn)
	case "INCR":
		return handleIncr(args[1:], conn)

	//stream
	case "XADD":
		return handleXadd(args[1:], conn)
	case "XRANGE":
		return handleXrange(args[1:], conn)
	case "XREAD":
		return handleXread(args[1:], conn)

	//list
	case "RPUSH":
		return handleRpush(args[1:], conn)
	case "LPUSH":
		return handleLpush(args[1:], conn)
	case "LRANGE":
		return handlLrange(args[1:], conn)
	case "LLEN":
		return handlLlen(args[1:], conn)
	case "LPOP":
		return handlLpop(args[1:], conn)
	case "BLPOP":
		return handlBlpop(args[1:], conn)

	//other
	case "PING":
		return handlePing(conn)
	case "ECHO":
		return handleEcho(args[1:], conn)
	case "TYPE":
		return handleType(args[1:], conn)
	case "MULTI":
		return handleMulti(args[1:], conn)
	case "EXEC":
		return handleExec(args[1:], conn)

	default:
		return errors.New("Bad command")
	}
}
