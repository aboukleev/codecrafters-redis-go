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

func handleInfo(args []string, wr io.Writer) error {
	if replicaOf == "" {
		return marshalBulkString("role:master", wr)
	} else {
		return marshalBulkString("role:slave", wr)
	}

}
