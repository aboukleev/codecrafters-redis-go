package main

import (
	"io"
	"strconv"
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

func handleReplconf(args []string, wr io.ReadWriter, state clientState) error {
	println("GOT REPLCONF")
	if args[0] == "GETACK" && args[1] == "*" && masterConnection != nil {
		println("Master requested ACK")
		return marshalArrayOfBulkStrings([]string{"REPLCONF", "ACK", strconv.Itoa(state.bytesGot)}, masterConnection)
	}
	return marshalSimpleString("OK", wr)
}
