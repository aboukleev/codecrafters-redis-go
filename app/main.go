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
	replicaFlag := flag.CommandLine.String("replicaof", "", "run as a replica of a master")
	flag.Parse()

	l, err := net.Listen("tcp", "127.0.0.1:"+strconv.FormatInt(int64(*portArg), 10))
	if err != nil {
		fmt.Println("Failed to start connection ", err)
		os.Exit(1)
	}
	defer l.Close()
	fmt.Println("Listening on ", l.Addr().String())

	if replicaFlag != nil && *replicaFlag != "" {
		if err := startReplica(*replicaFlag, *portArg); err != nil {
			fmt.Println("Error starting replica", err.Error())
		}
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handleConnectionAsMaster(conn)
	}

}

func sendRequest(r *bufio.Reader, wr io.Writer, request ...string) ([]string, error) {
	replicaLock.Lock()
	defer replicaLock.Unlock()

	fmt.Println("Request: ", fmt.Sprintf("%v", request))
	if err := marshalArrayOfBulkStrings(request, wr); err != nil {
		return nil, err
	}
	resp, _, err := parse(r)
	if err != nil {
		return nil, err
	}
	fmt.Println("Response: ", fmt.Sprintf("%v", resp))
	return resp, err
}
