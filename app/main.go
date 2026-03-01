package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
)

var vals = make(map[string]string)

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

func handleConnection(conn net.Conn) error {
	println("Connection: ", conn.RemoteAddr().String())
	defer func() { println("Connection processing finished", conn.RemoteAddr().String()) }()

	reader := bufio.NewReader(conn)

	for {
		args, err := parseRequest(reader)
		if err == io.EOF {
			break
		}
		fmt.Fprintf(os.Stdout, "Args:%v\n", args)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			continue
		}
		err = handleCommand(args, conn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			continue
		}
	}

	return nil
}

func parseRequest(r *bufio.Reader) ([]string, error) {
	b, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	switch b {
	case '*':
		return parseArrayOfBulkStrings(r)
	default:
		return nil, errors.New("Unsupported type")
	}
}

func parseArrayOfBulkStrings(r *bufio.Reader) ([]string, error) {
	lengthStr, err := r.ReadString('\r')
	if err != nil {
		return nil, err
	}
	b, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	if b != '\n' {
		return nil, errors.New("Bad delimiter")
	}
	length, err := strconv.ParseInt(lengthStr[:len(lengthStr)-1], 0, 0)
	if err != nil {
		return nil, err
	}
	if length == -1 {
		return nil, nil
	}
	args := make([]string, 0, length)
	for i := 0; i < int(length); i++ {
		str, err := parseBulkString(r)
		if err != nil {
			return nil, err
		}
		args = append(args, str)
	}
	if len(args) < int(length) {

		return nil, errors.New("Less array elements read than specified")
	}
	return args, nil
}

func parseBulkString(r *bufio.Reader) (string, error) {
	b, err := r.ReadByte()
	if err != nil {
		return "", err
	}
	if b != '$' {
		return "", errors.New("Not a bulk string")
	}
	lengthStr, err := r.ReadString('\r')
	if err != nil {
		return "", err
	}
	b, err = r.ReadByte()
	if err != nil {
		return "", err
	}
	if b != '\n' {
		return "", errors.New("Bad delimiter")
	}
	length, err := strconv.ParseInt(lengthStr[:len(lengthStr)-1], 0, 0)
	if err != nil {
		return "", err
	}
	if length == -1 {
		return "", nil
	}
	buf := make([]byte, length+2)
	n, err := io.ReadFull(r, buf)
	if err != nil {
		return "", err
	}
	if n < int(length+2) {
		return "", errors.New("Incorrect length string")
	}
	if buf[length] != '\r' || buf[length+1] != '\n' {
		return "", errors.New("Incorrect delimiter")
	}
	return string(buf[:len(buf)-2]), nil
}

func handleCommand(args []string, conn net.Conn) error {
	cmd := strings.ToUpper(args[0])

	switch cmd {
	case "PING":
		return handlePing(conn)
	case "ECHO":
		return handleEcho(args[1:], conn)
	case "SET":
		return handleSet(args[1:], conn)
	case "GET":
		return handleGet(args[1:], conn)
	default:
		return errors.New("Bad command")
	}
}

func handlePing(conn net.Conn) error {
	_, err := fmt.Fprintf(conn, "+PONG\r\n")
	return err
}

func handleEcho(args []string, conn net.Conn) error {
	if len(args) < 1 {
		return errors.New("Echo requieres argument")
	}
	fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(args[0]), args[0])
	return nil
}

func handleSet(args []string, conn net.Conn) error {
	if len(args) < 2 {
		return errors.New("Set requieres argument")
	}
	vals[args[0]] = args[1]
	fmt.Fprintf(conn, "+OK\r\n")
	return nil
}

func handleGet(args []string, conn net.Conn) error {
	if len(args) < 1 {
		return errors.New("Get requieres argument")
	}
	val, ok := vals[args[0]]
	if ok {
		fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(val), val)
	} else {
		fmt.Fprintf(conn, "$-1\r\n")
	}

	return nil
}
