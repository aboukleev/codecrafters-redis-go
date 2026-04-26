package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

func init() {
	multi.register()
	exec.register()
	discard.register()
}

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

var multi = command{
	name: "MULTI",
	handler: func(cl *client, m msg) (result, error) {
		cl.transaction.started = true
		cl.transaction.queue = []msg{}
		fmt.Printf("%v. Started transaction.\n", cl)
		return result{msg{STRING_T, "OK", 0}, false, nil}, nil
	},
}

var exec = command{
	name: "EXEC",
	handler: func(cl *client, m msg) (result, error) {
		if !cl.transaction.started {
			return result{msg{ERROR_T, errors.New("EXEC without MULTI"), 0}, false, nil}, nil
		} else {
			fmt.Printf("%v. Executing transaction\n", cl)
			res := result{msg{DO_NOT_MARSHAL_T, nil, 0}, false, cl.transaction.queue}
			cl.transaction = transaction{}
			return res, nil
		}
	}}

var discard = command{
	name: "DISCARD",
	handler: func(cl *client, m msg) (result, error) {
		if !cl.transaction.started {
			return result{msg{ERROR_T, errors.New("DISCARD without MULTI"), 0}, false, nil}, nil
		} else {
			fmt.Printf("%v. Discarded transaction.\n", cl)
			cl.transaction = transaction{}
			return result{msg{STRING_T, "OK", 0}, false, nil}, nil
		}
	}}
