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
	if _, err := fmt.Fprintf(wr, "*%d\r\n", size); err != nil {
		return err
	}
	return nil
}

func marshalNilArray(wr io.Writer) error {
	if _, err := fmt.Fprintf(wr, "*-1\r\n"); err != nil {
		return err
	}
	return nil
}

func marshalEmptyArray(wr io.Writer) error {
	if _, err := fmt.Fprintf(wr, "*0\r\n"); err != nil {
		return err
	}
	return nil
}

func marshalInt(i int, wr io.Writer) error {
	_, err := fmt.Fprintf(wr, ":%d\r\n", i)
	return err
}

func marshalStringAsInt(i string, wr io.Writer) error {
	_, err := fmt.Fprintf(wr, ":%s\r\n", i)
	return err
}

func marshalNilBulkString(wr io.Writer) error {
	if _, err := fmt.Fprintf(wr, "$-1\r\n"); err != nil {
		return err
	}
	return nil
}

func marshalBulkString(str string, wr io.Writer) error {
	if _, err := fmt.Fprintf(wr, "$%d\r\n", len(str)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(wr, "%v\r\n", str); err != nil {
		return err
	}
	return nil
}

func marshalSimpleString(str string, wr io.Writer) error {
	if _, err := fmt.Fprintf(wr, "+%s\r\n", str); err != nil {
		return err
	}
	return nil
}

func marshalError(err error, wr io.Writer) error {
	if _, err := fmt.Fprintf(wr, "-ERR %v\r\n", err); err != nil {
		return err
	}
	return nil
}

func marshalRdb(rdb []byte, wr io.Writer) error {
	if _, err := wr.Write([]byte(fmt.Sprintf("$%d\r\n", len(rdb)))); err != nil {
		return err
	}
	if _, err := wr.Write(rdb); err != nil {
		return err
	}
	return nil
}
