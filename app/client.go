package main

import (
	"bufio"
	"fmt"
	"net"
	"sync"
	"time"
)

type state int

type role int

// which role client is in
const (
	CLI role = iota
	REPLICA
	MASTER
)

func (r role) String() string {
	switch r {
	case REPLICA:
		return "REPLICA"
	case MASTER:
		return "MASTER"
	default:
		return "CLI"
	}
}

type transaction struct {
	inprogress  bool
	queue       []msg
	watchedKeys map[string]time.Time
}

type client struct {
	conn net.Conn
	r    *bufio.Reader
	role
	transaction
	inBytes  int //bytes of requests got from client
	outBytes int //bytes of requests (replicated commands, PING, REPLCONFG to replica) sent to client. Response bytes not counted here
	//wait on the channel for responses from client
	respChannel   chan msg
	lock          *sync.Mutex
	subscribeMode bool
	*user
	authenticated bool
}

func (c *client) String() string {
	return fmt.Sprintf("%v: %v->%v. In: %d. Out:%d", c.role, c.conn.RemoteAddr(), c.conn.LocalAddr(), c.inBytes, c.outBytes)
}

// send request to client
func sendRequest(cl *client, timeout time.Duration, request ...string) (msg, error) {
	n, err := marshalArrayOfBulkStrings(request, cl.conn)
	if err != nil {
		return msg{}, err
	}
	cl.outBytes += n
	fmt.Printf("%v. Sent request: %v\n", cl, request)
	var interr = time.After(timeout)
	select {
	case resp := <-cl.respChannel:
		fmt.Printf("%v. Got response: %v %v\n", cl, resp.msgType, resp.val)
		return resp, nil
	case t := <-interr:
		return msg{}, fmt.Errorf("Request timeout at : %v\n", t)
	}
}
