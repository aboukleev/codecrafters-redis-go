package main

import (
	"fmt"
	"io"
)

func marshalArrayOfBulkStrings(arr []string, wr io.Writer) (int, error) {
	n, err := marshalArray(len(arr), wr)
	if err != nil {
		return 0, err
	}
	for i := range arr {
		n1, err := marshalBulkString(arr[i], wr)
		if err != nil {
			return 0, err
		}
		n += n1
	}
	return n, nil
}

func marshalArray(size int, wr io.Writer) (int, error) {
	return writeFully(wr, fmt.Appendf(nil, "*%d\r\n", size))
}

func marshalNilArray(wr io.Writer) (int, error) {
	return writeFully(wr, []byte("*-1\r\n"))
}

func marshalEmptyArray(wr io.Writer) (int, error) {
	return writeFully(wr, []byte("*0\r\n"))
}

func marshalInt(i int, wr io.Writer) (int, error) {
	return writeFully(wr, fmt.Appendf(nil, ":%d\r\n", i))
}

func marshalStringAsInt(i string, wr io.Writer) (int, error) {
	return writeFully(wr, fmt.Appendf(nil, ":%s\r\n", i))
}

func marshalNilBulkString(wr io.Writer) (int, error) {
	return writeFully(wr, []byte("$-1\r\n"))
}

func marshalBulkString(str string, wr io.Writer) (int, error) {
	n, err := writeFully(wr, fmt.Appendf(nil, "$%d\r\n", len(str)))
	if err != nil {
		return 0, err
	}
	n1, err := writeFully(wr, fmt.Appendf(nil, "%v\r\n", str))
	if err != nil {
		return 0, err
	}
	return n + n1, err
}

func marshalSimpleString(str string, wr io.Writer) (int, error) {
	return writeFully(wr, fmt.Appendf(nil, "+%s\r\n", str))
}

func marshalError(err error, wr io.Writer) (int, error) {
	return writeFully(wr, fmt.Appendf(nil, "-ERR %v\r\n", err))
}

func marshalRdb(rdb []byte, wr io.Writer) (int, error) {
	n, err := writeFully(wr, fmt.Appendf(nil, "$%d\r\n", len(rdb)))
	if err != nil {
		return 0, err
	}
	n1, err := writeFully(wr, rdb)
	if err != nil {
		return 0, err
	}
	return n + n1, err
}

// ensures full write
func writeFully(wr io.Writer, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := wr.Write(buf[total:])
		if err != nil {
			return 0, err
		}
		total += n
	}
	return len(buf), nil
}
