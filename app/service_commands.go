package main

import (
	"encoding/hex"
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
	if err := marshalSimpleString("FULLRESYNC 8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb 0", wr); err != nil {
		return err
	}
	rdb, err := hex.DecodeString("524544495330303131fa0972656469732d76657205372e32" +
		"2e30fa0a72656469732d62697473c040fa056374696d65c26d08bc65fa08757365642d6d656dc" +
		"2b0c41000fa08616f662d62617365c000fff06e3bfec0ff5aa2")
	if err != nil {
		return err
	}
	return marshalRdb(rdb, wr)
}
