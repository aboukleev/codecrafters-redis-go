package main

import (
	"bufio"
	"fmt"
	"net"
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
	return fmt.Sprintf("%v: %v->%v. In: %d. Out:%d",
		c.role, c.conn.RemoteAddr(), c.conn.LocalAddr(), c.inBytes, c.outBytes)
}
