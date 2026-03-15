package main

import (
	"io"
)

func handlePing(wr io.Writer) error {
	return marshalSimpleString("PONG", wr)
}

func handleEcho(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "ECHO", "arg1"); err != nil {
		return err
	}
	return marshalBulkString(args[0], wr)
}

func handleMulti(args []string, wr io.Writer) error {
	return marshalSimpleString("OK", wr)
}

func handleExec(args []string, wr io.Writer) error {
	return marshalSimpleString("EXEC without MULTI", wr)
}
