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
		fmt.Printf("%v. Connection is closed.\n", cl)
	}()

	for {
		m, err := parseMsg(cl.r)
		if err == io.EOF {
			return
		}
		if err != nil {
			fmt.Printf("%v. Error parsing msg: %v.\n", cl, err)
			return
		}

		//request
		if m.msgType == ARR_STRING_T {
			err := handleRequest(m, cl)
			if err != nil {
				fmt.Printf("%v. Error handling request: %v\n", cl, err)
				if cl.role != MASTER {
					if _, err := marshal(msg{ERROR_T, err, 0}, cl.conn); err != nil {
						return
					}
				}
			}
			continue
		}

		//responses
		if cl.role == MASTER && m.msgType == STRING_T && strings.HasPrefix(m.val.(string), "FULLRESYNC") {
			//rdb file comes after FULLRESYNC
			rdb, err := parseRdb(cl.r)
			if err != nil {
				fmt.Printf("%v. Error performing handshake with master %v\n", cl, err)
				return
			}
			cl.respChannel <- msg{ARRAY_OF_MSG_T, []msg{m, rdb}, 0}
		} else {
			cl.respChannel <- m
		}

	}
}

func handleRequest(m msg, cl *client) error {
	fmt.Printf("%v. Handle command in msg: %v %v\n", cl, m.msgType, m.val)
	if m.msgType != ARR_STRING_T {
		return errors.New("ERR Command must be array of strings")
	}
	if len(m.val.([]string)) == 0 {
		return errors.New("ERR Command must have name")
	}
	name := strings.ToUpper(m.val.([]string)[0])
	cmd, ok := commands[name]
	if !ok {
		return fmt.Errorf("ERR Command %s not supported", name)
	}

	if !cmd.allowUnauthenticated && !cl.authenticated {
		return errors.New("NOAUTH Authentication required.")
	}

	//handle command
	var res result
	var err error

	if cl.subscribeMode && !cmd.subscribeMode {
		return fmt.Errorf("ERR can't execute '%s' in subscribe mode", name)
	}

	if cl.transaction.inprogress {
		//if in transaction most commands are just queued
		//without applying to storage
		res, err = cmd.transactionHandler(cl, m)
	} else {
		res, err = cmd.handler(cl, m)
	}

	if err != nil {
		return err
	}

	cl.inBytes += m.lenBytes

	switch cl.role {
	case CLI:
		err := writeToAof(m, res)
		if err != nil {
			fmt.Printf("%v. Error perstiting command to AOF: %v\n", cl, err)
		}
		resendCommandToReplicas(m, res, cl)
		if _, err := marshal(res.outMsg, cl.conn); err != nil {
			return err
		}
	case REPLICA:
		//master does not replicates commands from replica
		if _, err := marshal(res.outMsg, cl.conn); err != nil {
			return err
		}
	case MASTER:
		//master requests how many bytes replica processed
		if name == "REPLCONF" {
			if _, err := marshal(res.outMsg, cl.conn); err != nil {
				return err
			}
		} else {
			//replica does not responds to other commands from master
			resendCommandToReplicas(m, res, cl)
		}
	}

	return nil
}
