package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"
)

func main() {
	portArg := flag.CommandLine.Int("port", 6379, "server port")
	replicaFlag := flag.CommandLine.String("replicaof", "", "run as a replica of a master")
	flag.Parse()

	l, err := net.Listen("tcp", "127.0.0.1:"+strconv.FormatInt(int64(*portArg), 10))
	fmt.Printf("Redis server listening on: %s\n", l.Addr().String())
	if err != nil {
		fmt.Printf("Failed to start connection %v \n", err)
		os.Exit(1)
	}
	defer l.Close()

	if replicaFlag != nil && *replicaFlag != "" {
		if err := startReplica(*replicaFlag, *portArg); err != nil {
			fmt.Printf("Error starting replica %v", err)
		}
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		cl := &client{
			conn,
			bufio.NewReader(conn),
			WAIT_REQUEST,
			CLI,
			transaction{},
			0,
			0,
			make(chan msg, 1),
		}
		go handleConnection(cl)
	}
}

func sendRequest(cl *client, request ...string) ([]string, error) {

	if _, err := marshalArrayOfBulkStrings(request, cl.conn); err != nil {
		return nil, err
	}
	fmt.Printf("%v. Sent request: %v\n", cl, request)
	resp, _, err := parse(cl.r)
	if err != nil {
		return nil, err
	}
	fmt.Printf("%v. Got response: %v\n", cl, resp)
	return resp, err
}

func sendRequestInterruptibly(cl *client, timeout time.Duration, request ...string) (msg, error) {
	cl.state = WAIT_RESPONSE
	if _, err := marshalArrayOfBulkStrings(request, cl.conn); err != nil {
		return msg{}, err
	}
	fmt.Printf("%v. Sent request: %v\n", cl, request)
	var interr = time.After(timeout)
	select {
	case resp := <-cl.respChannel:
		fmt.Printf("%v. Got response: %v\n", cl, resp)
		cl.state = WAIT_REQUEST
		return resp, nil
	case t := <-interr:
		cl.state = WAIT_REQUEST
		return msg{}, fmt.Errorf("%v. Request timeout at : %v\n", cl, t)
	}
}
