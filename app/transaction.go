package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
)

func handleTransaction(args []string, queue [][]string, conn net.Conn) (bool, [][]string, error) {
	cmd := strings.ToUpper(args[0])
	switch cmd {
	case "MULTI":
		return true, queue, errors.New("Cannot start new transaction until the current transaction has been processed")
	case "EXEC":
		if err := marshalArray(len(queue), conn); err != nil {
			return false, nil, err
		}
		for _, c := range queue {
			_, err := handleCommand(c, conn, true)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error processing command: %v\n", err)
				err := marshalError(err, conn)
				if err != nil {
					break
				}
				continue
			}
		}
		return false, nil, nil
	case "DISCARD":
		return false, nil, marshalSimpleString("OK", conn)
	default:
		return true, append(queue, args), marshalSimpleString("QUEUED", conn)
	}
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
