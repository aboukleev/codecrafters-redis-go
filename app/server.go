package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

func handleConnection(cl *client) {
	defer func() {
		cl.conn.Close()
		fmt.Printf("%v. Closed\n", cl)
	}()

	for {
		m, err := parseMsg(cl.r)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("%s. Parse error:%v\n", cl, err)
			continue
		}

		fmt.Printf("%v. State: %v. Message got: %v.\n", cl, cl.state, m)

		switch cl.state {
		case WAIT_REQUEST:
			err = handleRequest(m, cl)
			cl.inBytes += m.lenBytes
		case WAIT_RESPONSE:
			cl.respChannel <- m
		}

		if err != nil {
			cl.state = WAIT_REQUEST
			fmt.Printf("%v. Error handling request: %v\n", cl, err)
			if _, err := marshal(msg{ERROR_T, err, 0}, cl.conn); err != nil {
				break
			}
		}

	}
}

func handleRequest(m msg, cl *client) error {
	fmt.Printf("%v. Handle command in msg: %v\n", cl, m.val)
	if m.msgType != ARR_STRING_T {
		return errors.New("Command must be array of strings")
	}
	if len(m.val.([]string)) == 0 {
		return errors.New("Command must have name")
	}
	name := strings.ToUpper(m.val.([]string)[0])
	cmd, ok := commands[name]
	if !ok {
		return fmt.Errorf("Command %s not supported", name)
	}

	var res result
	var err error

	if cl.transaction.inprogress {
		res, err = cmd.transactionHandler(cl, m)
	} else {
		res, err = cmd.handler(cl, m)
	}

	if err != nil && cl.role == CLI {
		return err
	}

	if cl.role != MASTER || name == "REPLCONF" {
		if _, err := marshal(res.outMsg, cl.conn); err != nil {
			return err
		}
	}

	resendCommandToReplicas(m, res, cl)

	return nil
}
