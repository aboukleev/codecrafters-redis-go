package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
)

func handleTransaction(args []string, wr net.Conn, state clientState) (clientState, error) {
	cmd := strings.ToUpper(args[0])
	switch cmd {
	case "MULTI":
		return clientState{nil, true, state.bytesGot, state.conId}, nil
	case "EXEC":
		println("Executing transaction")
		if _, err := marshalArray(len(state.transactionCommands), wr); err != nil {
			return clientState{}, err
		}
		for _, c := range state.transactionCommands {
			_, err, stateChanged := handleCommandAsMaster(c, wr, state)
			resendCommandToReplicas(c, stateChanged, state)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error processing command: %v\n", err)
				if _, err := marshalError(err, wr); err != nil {
					return clientState{}, err
				}
				continue
			}
		}
		return clientState{}, nil
	case "DISCARD":
		println("Discrarded transaction")
		if _, err := marshalSimpleString("OK", wr); err != nil {
			return clientState{}, err
		}
		return clientState{}, nil
	default:
		println("Queued command")
		if _, err := marshalSimpleString("QUEUED", wr); err != nil {
			return clientState{}, err
		}
		return clientState{append(state.transactionCommands, args), true, state.bytesGot, state.conId}, nil
	}
}

func handleMulti(args []string, wr io.Writer, state clientState) (clientState, error) {
	println("Started transaction")
	_, err := marshalSimpleString("OK", wr)
	return clientState{nil, true, state.bytesGot, state.conId}, err
}

func handleExec(args []string, wr io.Writer, state clientState) (clientState, error) {
	return state, errors.New("EXEC without MULTI")
}

func handleDiscard(args []string, wr io.Writer, state clientState) (clientState, error) {
	if !state.inTrans {
		return state, errors.New("DISCARD without MULTI")
	} else {
		_, err := marshalEmptyArray(wr)
		return clientState{nil, false, state.bytesGot, state.conId}, err
	}
}
