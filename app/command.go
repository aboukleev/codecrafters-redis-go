package main

import (
	"fmt"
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

func validateNumOfArgs(args []string, command string, requiredArgNames ...string) error {
	if len(args) < len(requiredArgNames) {
		return fmt.Errorf("%s requires args: %v", command, requiredArgNames)
	} else {
		return nil
	}
}
