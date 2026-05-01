package main

import (
	"bufio"
	"fmt"
	"net"
	"time"
)

type state int

const (
	WAIT_REQUEST state = iota
	WAIT_RESPONSE
)

type role int

const (
	CLI role = iota
	REPLICA
	MASTER
	UNKNOWN
)

func (r role) String() string {
	switch r {
	case CLI:
		return "CLI"
	case REPLICA:
		return "REPLICA"
	case MASTER:
		return "MASTER"
	default:
		return "UNKNOWN"
	}
}

type transaction struct {
	inprogress bool
	queue      []msg
}

type client struct {
	conn net.Conn
	r    *bufio.Reader
	state
	role
	transaction
	inBytes     int
	outBytes    int
	respChannel chan msg
}

func (c client) String() string {
	return fmt.Sprintf("%20s. %v: %v->%v. Tr. %v:",
		time.Now().Format("2006-01-02 15:04:05.000"),
		c.role, c.conn.RemoteAddr(), c.conn.LocalAddr(), c.transaction.inprogress)
}
