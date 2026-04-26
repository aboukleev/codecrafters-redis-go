package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
)

func handleConnection(conn net.Conn) {
	cl := client{
		conn,
		bufio.NewReader(conn),
		WAIT_REQUEST,
		CLI,
		transaction{},
	}
	defer func() {
		conn.Close()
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

		if cl.state == WAIT_REQUEST {
			err := handleRequest(m, &cl)
			if err != nil {
				fmt.Printf("%v. Error handling request: %v\n", cl, err)
				if _, err := marshal(msg{ERROR_T, err, 0}, cl.conn); err != nil {
					break
				}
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

	if cl.transaction.started && name != "EXEC" {
		cl.transaction.queue = append(cl.transaction.queue, m)
		res = result{msg{STRING_T, "QUEUED", 0}, false, nil}
	} else {
		res, err = cmd.handler(cl, m)
	}

	if err != nil {
		return err
	}

	if len(res.outCmds) > 0 {
		res = handleOutCmds(res.outCmds, cl)
	}

	if _, err := marshal(res.outMsg, cl.conn); err != nil {
		return err
	}

	return nil
}

func handleOutCmds(outCmds []msg, cl *client) result {
	cmdResults := []msg{}
	for _, outCmd := range outCmds {
		name := strings.ToUpper(outCmd.val.([]string)[0])
		cmd, ok := commands[name]
		if ok {
			res, err := cmd.handler(cl, outCmd)
			if err != nil {
				cmdResults = append(cmdResults, msg{ERROR_T, err, 0})
			} else {
				cmdResults = append(cmdResults, res.outMsg)
			}
		}
	}
	return result{msg{ARRAY_OF_MSG_T, cmdResults, 0}, true, nil}
}
