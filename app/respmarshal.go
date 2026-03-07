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
		if _, err := fmt.Fprintf(conn, "$%d\r\n", len(arr[i])); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(conn, "%v\r\n", arr[i]); err != nil {
			return err
		}
	}
	return nil
}

func marshalInt(i int, conn net.Conn) error {
	_, err := fmt.Fprintf(conn, ":%d\r\n", i)
	return err
}