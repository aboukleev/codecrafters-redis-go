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
	case '-':
		return parseSimpleString(r)
	default:
		return nil, 0, errors.New("Unsupported type beginning with symbol: " + string(b))
	}
}

type msgType int

const (
	_ msgType = iota
	ARR_STRING_T
	NIL_ARRAY_T
	STRING_T
	BULK_STRING_T
	NIL_BULK_STRING_T
	INT_T
	ARR_STREAM_T
	ERROR_T
	DO_NOT_MARSHAL_T
	ARRAY_OF_MSG_T
)

type msg struct {
	msgType
	val      any
	lenBytes int
}

func parseMsg(r *bufio.Reader) (msg, error) {
	b, err := r.ReadByte()
	if err != nil {
		return msg{}, err
	}
	switch b {
	case '*':
		args, n, err := parseArrayOfBulkStrings(r)
		return msg{ARR_STRING_T, args, n}, err
	case '+':
		args, n, err := parseSimpleString(r)
		return msg{STRING_T, args[0], n}, err
	case '-':
		args, n, err := parseSimpleString(r)
		return msg{ERROR_T, errors.New(args[0]), n}, err
	case '$':
		args, n, err := parseBulkString(r)
		return msg{BULK_STRING_T, args[0], n}, err
	default:
		return msg{}, errors.New("Unsupported type beginning with symbol: " + string(b))
	}
}

func parseSimpleString(r *bufio.Reader) ([]string, int, error) {
	str, err := readString(r)
	if err != nil {
		return nil, 0, err
	}
	return []string{str}, 1 + len(str) + 2, nil
}

func parseArrayOfBulkStrings(r *bufio.Reader) ([]string, int, error) {

	lengthStr, err := readString(r)
	if err != nil {
		return nil, 0, err
	}
	length, err := strconv.ParseInt(lengthStr, 0, 0)
	if err != nil {
		return nil, 0, err
	}
	if length == -1 {
		return nil, 4, nil
	}
	args := make([]string, 0, length)
	gotBytes := 1 + len(strconv.Itoa(int(length))) + 2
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

func readString(r *bufio.Reader) (string, error) {
	str, err := r.ReadString('\r')
	if err != nil {
		return "", err
	}
	//reading \n
	b, err := r.ReadByte()
	if err != nil {
		return "", err
	}
	if b != '\n' {
		return "", errors.New("String should be ended in \r\n")
	}
	return str[:len(str)-1], nil
}

func parseBulkString(r *bufio.Reader) (string, int, error) {
	b, err := r.ReadByte()
	if err != nil {
		return "", 0, err
	}
	if b != '$' {
		return "", 0, errors.New("Not a bulk string. Got symbol " + string(b))
	}
	lengthStr, err := readString(r)
	if err != nil {
		return "", 0, err
	}
	length, err := strconv.Atoi(lengthStr)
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
	lb, err := r.ReadByte()
	if err != nil {
		return err
	}
	if lb != '$' {
		return errors.New("Bad RDB file start: " + string(lb))
	}
	lStr, err := readString(r)
	if err != nil {
		return err
	}
	ln, err := strconv.Atoi(lStr)
	if err != nil {
		return err
	}
	rdb := make([]byte, ln)
	if n, err := io.ReadFull(r, rdb); n < ln {
		return fmt.Errorf("Read less than declared RDB length: %d insteadd of %d", n, ln)
	} else if err != nil {
		return err
	}
	return nil

}
