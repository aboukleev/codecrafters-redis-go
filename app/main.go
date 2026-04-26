package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
)

type clientState struct {
	transactionCommands [][]string
	inTrans             bool
	bytesGot            int
	conId               string
}

func main() {
	portArg := flag.CommandLine.Int("port", 6379, "server port")
	flag.Parse()

	l, err := net.Listen("tcp", "127.0.0.1:"+strconv.FormatInt(int64(*portArg), 10))
	fmt.Printf("Redis server listening on: %s\n", l.Addr().String())
	if err != nil {
		fmt.Printf("Failed to start connection %v \n", err)
		os.Exit(1)
	}
	defer l.Close()

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handleConnection(conn)
	}
}

func main2() {
	portArg := flag.CommandLine.Int("port", 6379, "server port")
	replicaFlag := flag.CommandLine.String("replicaof", "", "run as a replica of a master")
	flag.Parse()

	l, err := net.Listen("tcp", "127.0.0.1:"+strconv.FormatInt(int64(*portArg), 10))
	if err != nil {
		fmt.Printf("Failed to start connection %v \n", err)
		os.Exit(1)
	}
	defer l.Close()

	fmt.Println("Listening on ", l.Addr().String())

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
		go handleConnection(conn)
	}

}

func sendRequest(connId string, r *bufio.Reader, wr io.Writer, request ...string) ([]string, error) {

	if _, err := marshalArrayOfBulkStrings(request, wr); err != nil {
		return nil, err
	}
	fmt.Printf("%s. Sent request: %v\n", connId, request)
	resp, _, err := parse(r)
	if err != nil {
		return nil, err
	}
	fmt.Printf("%s. Got response: %v\n", connId, resp)
	return resp, err
}
