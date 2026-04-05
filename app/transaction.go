package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func handleTransaction(args []string, conn io.ReadWriter, state clientState) (clientState, error) {
	cmd := strings.ToUpper(args[0])
	switch cmd {
	case "MULTI":
		return clientState{nil, true, state.bytesGot, state.connectionId}, nil
	case "EXEC":
		println("Executing transaction")
		if err := marshalArray(len(state.transactionCommands), conn); err != nil {
			return clientState{}, err
		}
		for _, c := range state.transactionCommands {
			_, err, stateChanged := handleCommand(c, conn, state)
			resendCommandToReplicas(c, stateChanged)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error processing command: %v\n", err)
				if err := marshalError(err, conn); err != nil {
					return clientState{}, err
				}
				continue
			}
		}
		return clientState{}, nil
	case "DISCARD":
		println("Discrarded transaction")
		if err := marshalSimpleString("OK", conn); err != nil {
			return clientState{}, err
		}
		return clientState{}, nil
	default:
		println("Queued command")
		if err := marshalSimpleString("QUEUED", conn); err != nil {
			return clientState{}, err
		}
		return clientState{append(state.transactionCommands, args), true, state.bytesGot, state.connectionId}, nil
	}
}

func handleMulti(args []string, wr io.Writer, state clientState) (clientState, error) {
	println("Started transaction")
	return clientState{nil, true, state.bytesGot, state.connectionId}, marshalSimpleString("OK", wr)
}

func handleExec(args []string, wr io.Writer, state clientState) (clientState, error) {
	return state, errors.New("EXEC without MULTI")
}

func handleDiscard(args []string, wr io.Writer, state clientState) (clientState, error) {
	if !state.inTransaction {
		return state, errors.New("DISCARD without MULTI")
	} else {
		return clientState{nil, false, state.bytesGot, state.connectionId}, marshalEmptyArray(wr)
	}
}
