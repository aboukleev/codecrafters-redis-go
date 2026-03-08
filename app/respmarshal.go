package main

import (
	"fmt"
	"net"
)

func marshalArrayOfStrings(arr []string, conn net.Conn) error {
	if _, err := fmt.Fprintf(conn, "*%d\r\n", len(arr)); err != nil {
		return err
	}
	for i := range arr {
		if err := marshalBulkString(arr[i], conn); err != nil {
			return err
		}
	}
	return nil
}

func marshalNilArray(conn net.Conn) error {
	if _, err := fmt.Fprintf(conn, "*-1\r\n"); err != nil {
		return err
	}
	return nil
}

func marshalInt(i int, conn net.Conn) error {
	_, err := fmt.Fprintf(conn, ":%d\r\n", i)
	return err
}

func marshalNilBulkString(conn net.Conn) error {
	if _, err := fmt.Fprintf(conn, "$-1\r\n"); err != nil {
		return err
	}
	return nil
}

func marshalBulkString(str string, conn net.Conn) error {
	if _, err := fmt.Fprintf(conn, "$%d\r\n", len(str)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(conn, "%v\r\n", str); err != nil {
		return err
	}
	return nil
}
