package main

import (
	"fmt"
	"io"
)

func marshalArrayOfBulkStrings(arr []string, wr io.Writer) (err error) {
	if err := marshalArray(len(arr), wr); err != nil {
		return err
	}
	for i := range arr {
		if err := marshalBulkString(arr[i], wr); err != nil {
			return err
		}
	}
	return nil
}

func marshalArray(size int, wr io.Writer) error {
	return writeFully(wr, fmt.Appendf(nil, "*%d\r\n", size))
}

func marshalNilArray(wr io.Writer) error {
	return writeFully(wr, []byte("*-1\r\n"))
}

func marshalEmptyArray(wr io.Writer) error {
	return writeFully(wr, []byte("*0\r\n"))
}

func marshalInt(i int, wr io.Writer) error {
	return writeFully(wr, fmt.Appendf(nil, ":%d\r\n", i))
}

func marshalStringAsInt(i string, wr io.Writer) error {
	return writeFully(wr, fmt.Appendf(nil, ":%s\r\n", i))
}

func marshalNilBulkString(wr io.Writer) error {
	return writeFully(wr, []byte("$-1\r\n"))
}

func marshalBulkString(str string, wr io.Writer) error {
	if err := writeFully(wr, fmt.Appendf(nil, "$%d\r\n", len(str))); err != nil {
		return err
	}
	return writeFully(wr, fmt.Appendf(nil, "%v\r\n", str))
}

func marshalSimpleString(str string, wr io.Writer) error {
	return writeFully(wr, fmt.Appendf(nil, "+%s\r\n", str))
}

func marshalError(err error, wr io.Writer) error {
	return writeFully(wr, fmt.Appendf(nil, "-ERR %v\r\n", err))
}

func marshalRdb(rdb []byte, wr io.Writer) error {
	if err := writeFully(wr, fmt.Appendf(nil, "$%d\r\n", len(rdb))); err != nil {
		return err
	}
	return writeFully(wr, rdb)
}

// ensures full write
func writeFully(wr io.Writer, buf []byte) error {
	total := 0
	for total < len(buf) {
		n, err := wr.Write(buf[total:])
		if err != nil {
			return err
		}
		total += n
	}
	return nil
}
