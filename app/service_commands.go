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
	if masterHost == "" {
		return marshalBulkString(
			`role:master
			master_replid:8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb
            master_repl_offset:0
	`, wr)
	} else {
		return marshalBulkString("role:slave", wr)
	}

}

func handleReplconf(args []string, wr io.Writer) error {
	return marshalSimpleString("OK", wr)

}

func handlePsync(args []string, wr io.Writer) error {
	return marshalSimpleString("FULLRESYNC 8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb 0", wr)

}
