package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func parse(r *bufio.Reader) ([]string, int, error) {
	b, err := r.ReadByte()
	if err != nil {
		return nil, 0, err
	}
	switch b {
	case '*':
		return parseArrayOfBulkStrings(r)
	case '+':
		return parseSimpleString(r)
	default:
		return nil, 0, errors.New("Unsupported type")
	}
}

func parseSimpleString(r *bufio.Reader) ([]string, int, error) {
	str, err := r.ReadString('\r')
	if err != nil {
		return nil, 0, err
	} else {
		return []string{str}, 1 + len(str), nil
	}
}

func parseArrayOfBulkStrings(r *bufio.Reader) ([]string, int, error) {

	lengthStr, err := r.ReadString('\r')
	if err != nil {
		return nil, 0, err
	}
	b, err := r.ReadByte()
	if err != nil {
		return nil, 0, err
	}
	if b != '\n' {
		return nil, 0, errors.New("Bad delimiter")
	}
	length, err := strconv.ParseInt(lengthStr[:len(lengthStr)-1], 0, 0)
	if err != nil {
		return nil, 0, err
	}
	if length == -1 {
		return nil, 0, nil
	}
	args := make([]string, 0, length)
	gotBytes := 1 + len(strconv.Itoa(int(length)))
	for i := 0; i < int(length); i++ {
		str, b, err := parseBulkString(r)
		if err != nil {
			return nil, 0, err
		}
		args = append(args, str)
		gotBytes += b
	}
	if len(args) < int(length) {

		return nil, 0, errors.New("Less array elements read than specified")
	}
	return args, gotBytes, nil
}

func parseBulkString(r *bufio.Reader) (string, int, error) {
	b, err := r.ReadByte()
	if err != nil {
		return "", 0, err
	}
	if b != '$' {
		return "", 0, errors.New("Not a bulk string")
	}
	lengthStr, err := r.ReadString('\r')
	if err != nil {
		return "", 0, err
	}
	b, err = r.ReadByte()
	if err != nil {
		return "", 0, err
	}
	if b != '\n' {
		return "", 0, errors.New("Bad delimiter")
	}
	length, err := strconv.Atoi(lengthStr[:len(lengthStr)-1])
	if err != nil {
		return "", 0, err
	}
	if length == -1 {
		return "", 5, nil
	}
	buf := make([]byte, length+2)
	n, err := io.ReadFull(r, buf)
	if err != nil {
		return "", 0, err
	}
	if n < int(length+2) {
		return "", 0, errors.New("Incorrect length string")
	}
	if buf[length] != '\r' || buf[length+1] != '\n' {
		return "", 0, errors.New("Incorrect delimiter")
	}
	return string(buf[:len(buf)-2]),
		1 + len(strconv.Itoa(length)) + 2 + length + 2, //$1234\r\nstring\r\n
		nil
}

func validateNumOfArgs(args []string, command string, requiredArgNames ...string) error {
	if len(args) < len(requiredArgNames) {
		return fmt.Errorf("%s requires args: %v", command, requiredArgNames)
	} else {
		return nil
	}
}

func parseExpiryTime(unit string, amtStr string) (int, error) {
	var multiplier int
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
	return int(amt) * multiplier, nil
}

func receiveRdb(r *bufio.Reader) error {
	reader := bufio.NewReader(r)
	lb, err := reader.ReadByte()
	if err != nil {
		return err
	}
	if lb != '$' {
		return errors.New("Bad RDB file start")
	}
	lStr, err := reader.ReadString('\r')
	if err != nil {
		return err
	}
	ln, err := strconv.Atoi(lStr)
	if err != nil {
		return err
	}
	rdb := make([]byte, 0, ln)
	if n, err := reader.Read(rdb); n < ln {
		return errors.New("Read less than declared RDB length")
	} else if err != nil {
		return err
	}
	return nil

}
