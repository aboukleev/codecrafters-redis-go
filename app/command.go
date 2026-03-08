package main

import (
	"errors"
	"fmt"
	"io"
)

func handlePing(wr io.Writer) error {
	_, err := fmt.Fprintf(wr, "+PONG\r\n")
	return err
}

func handleEcho(args []string, wr io.Writer) error {
	if len(args) < 1 {
		return errors.New("Echo requieres argument")
	}
	fmt.Fprintf(wr, "$%d\r\n%s\r\n", len(args[0]), args[0])
	return nil
}


