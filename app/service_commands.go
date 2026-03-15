package main

import (
	"errors"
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

func handleMulti(args []string, wr io.Writer, inTransaction bool) (bool, error) {
	return true, marshalSimpleString("OK", wr)
}

func handleExec(args []string, wr io.Writer, inTransaction bool) (bool, error) {
	if !inTransaction {
		return false, errors.New("EXEC without MULTI")
	} else {
		return false, marshalEmptyArray(wr)
	}
}

func handleDiscard(args []string, wr io.Writer, inTransaction bool) (bool, error) {
	if !inTransaction {
		return false, errors.New("DISCARD without MULTI")
	} else {
		return false, marshalEmptyArray(wr)
	}
}
