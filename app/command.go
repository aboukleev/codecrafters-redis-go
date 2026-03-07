package main

import (
	"errors"
	"fmt"
	"net"
)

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
