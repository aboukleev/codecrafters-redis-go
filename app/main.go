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
	inTransaction := false

	for {
		println("In transaction", inTransaction)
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

		inTransaction, err = handleCommand(args, conn, inTransaction)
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

func handleCommand(args []string, conn net.Conn, inTransaction bool) (bool, error) {
	cmd := strings.ToUpper(args[0])

	if inTransaction {
		switch cmd {
		case "MULTI":
			//ignore
		case "EXEC":
			tr, err := handleExec(args[1:], conn, inTransaction)
			if err != nil {
				return inTransaction, err
			}
			return tr, nil
		default:
			return inTransaction, marshalSimpleString("QUEUED", conn)
		}
	}

	switch cmd {
	//single_value
	case "SET":
		return inTransaction, handleSet(args[1:], conn)
	case "GET":
		return inTransaction, handleGet(args[1:], conn)
	case "INCR":
		return inTransaction, handleIncr(args[1:], conn)

	//stream
	case "XADD":
		return inTransaction, handleXadd(args[1:], conn)
	case "XRANGE":
		return inTransaction, handleXrange(args[1:], conn)
	case "XREAD":
		return inTransaction, handleXread(args[1:], conn)

	//list
	case "RPUSH":
		return inTransaction, handleRpush(args[1:], conn)
	case "LPUSH":
		return inTransaction, handleLpush(args[1:], conn)
	case "LRANGE":
		return inTransaction, handlLrange(args[1:], conn)
	case "LLEN":
		return inTransaction, handlLlen(args[1:], conn)
	case "LPOP":
		return inTransaction, handlLpop(args[1:], conn)
	case "BLPOP":
		return inTransaction, handlBlpop(args[1:], conn)

	//other
	case "PING":
		return inTransaction, handlePing(conn)
	case "ECHO":
		return inTransaction, handleEcho(args[1:], conn)
	case "TYPE":
		return inTransaction, handleType(args[1:], conn)
	case "MULTI":
		tr, err := handleMulti(args[1:], conn, inTransaction)
		if err != nil {
			return inTransaction, nil
		}
		return tr, nil
	case "EXEC":
		tr, err := handleExec(args[1:], conn, inTransaction)
		if err != nil {
			return inTransaction, err
		}
		return tr, nil
	default:
		return inTransaction, errors.New("Bad command")
	}
}
