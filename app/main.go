package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type item struct {
	val string
	expiry int64
}

var vals = make(map[string]item)

func main() {
	fmt.Println("Logs from your program will appear here!")

	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to start connection ", err)
		os.Exit(1)
	}
	defer l.Close()
	fmt.Println("Listening on " + l.Addr().String())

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
	if len(args) == 2 {
		vals[args[0]] = item{args[1], math.MaxInt64}
	}
	if len(args) == 4 {
		expiry, err := parseExpiryTime(args[2], args[3])
		if err != nil {
			return err
		}
		vals[args[0]] = item{args[1], time.Now().UnixMilli() + int64(expiry)}
	}
	fmt.Fprintf(conn, "+OK\r\n")
	return nil
}

func handleGet(args []string, conn net.Conn) error {
	if len(args) < 1 {
		return errors.New("Get requieres argument")
	}
	item, ok := vals[args[0]]
	if !ok || item.expiry < time.Now().UnixMilli() {
		delete(vals, args[0])
		fmt.Fprintf(conn, "$-1\r\n")
	} else {
		fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(item.val), item.val)
	} 

	return nil
}


func parseExpiryTime(unit string, amtStr string) (int64, error) {
	var multiplier int64
	switch strings.ToUpper(unit) {
	case "EX":
		multiplier = 1000
	case "PX":
		multiplier = 1
	default:
		return 0, errors.New("Unsupported time unit")
	}

	amt, err := strconv.ParseInt(amtStr, 0, 0)
	if err != nil {
		return 0, err
	}
	return amt * multiplier, nil
}