package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
)

var masterHost string
var masterPort int
var readyLock sync.Mutex

type nullWriter struct {
}

func (nullWriter) Write(p []byte) (int, error) { return len(p), nil }

func startReplica(replicaArg string, replicaPort int) error {

	readyLock.Lock()
	defer readyLock.Unlock()

	hp := strings.Split(replicaArg, " ")
	if len(hp) < 2 {
		return errors.New("Cannot parse host port in --replicaof flag")
	}
	masterHost = hp[0]
	mp, err := strconv.Atoi(hp[1])
	if err != nil {
		return err
	}
	masterPort = mp
	masterConn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", masterHost, masterPort))
	if err != nil {
		return err
	}
	conId := "Replica con:" + masterConn.RemoteAddr().String() + "->" + masterConn.LocalAddr().String()
	fmt.Printf("%s. Opened.", conId)

	r := bufio.NewReader(masterConn)
	err = handshakeWithMaster(r, masterConn, replicaPort, conId)
	if err != nil {
		return err
	}
	go handleConnectionAsReplica(r, masterConn)
	return nil
}

func handshakeWithMaster(r *bufio.Reader, masterConn net.Conn, replicaPort int, connId string) error {
	fmt.Printf("%s. Handshake with master started.\n", connId)
	if _, err := sendRequest(connId, r, masterConn, "PING"); err != nil {
		return err
	}
	if _, err := sendRequest(connId, r, masterConn, "REPLCONF", "listening-port", strconv.Itoa(replicaPort)); err != nil {
		return err
	}
	if _, err := sendRequest(connId, r, masterConn, "REPLCONF", "capa", "psync2"); err != nil {
		return err
	}
	if _, err := sendRequest(connId, r, masterConn, "PSYNC", "?", "-1"); err != nil {
		return err
	}
	if err := receiveRdb(r); err != nil {
		return err
	}
	fmt.Printf("%s. Handshake with master finished.\n", connId)
	return nil
}

func handleConnectionAsReplica(r *bufio.Reader, conn net.Conn) (err error) {

	defer func() {
		conn.Close()
		fmt.Fprintf(os.Stdout, "Connection to master closed: %s", conn.RemoteAddr().String())
	}()

	state := clientState{}
	for {
		readyLock.Lock()
		readyLock.Unlock()

		//replica does not repond to master
		conId := "Replica conn: " + conn.RemoteAddr().String() + "->" + conn.LocalAddr().String()
		state, err = handleRequestAsReplica(state, r, conn, conId)
		if err == io.EOF {
			return err
		}
		if err != nil {
			fmt.Printf("Error on master request %v\n", err)
			return err
		}

	}
}

func handleRequestAsReplica(state clientState, r *bufio.Reader, wr io.Writer, conId string) (clientState, error) {

	state.conId = conId
	args, gotBytes, err := parse(r)
	state.bytesGot += gotBytes

	if err == io.EOF {
		fmt.Printf("%s. Closed.\n", conId)
		return state, err
	}

	fmt.Printf("%s. Got request.\n", conId)

	if err != nil {
		fmt.Printf("%s. Error parsing request: %v\n.", err, args)
		if err := marshalError(err, wr); err != nil {
			return state, err
		}
		return state, nil
	}

	fmt.Printf("%s. Processing request: %v. Bytes:%d.\n", conId, args, gotBytes)

	s, err, stateChanged := handleCommandAsReplica(args, wr, state)
	resendCommandToReplicas(args, stateChanged, state)
	state = s

	if err != nil {
		fmt.Printf("%s. Request: %v. Error processing: %v.\n", conId, args, err)
		if err := marshalError(err, wr); err != nil {
			return state, err
		}
	}

	fmt.Printf("%s. Request: %v. Processed.\n", conId, args)
	return state, nil
}

// bool - state changed
func handleCommandAsReplica(args []string, masterConn io.Writer, state clientState) (clientState, error, bool) {
	cmd := strings.ToUpper(args[0])
	//drop responses for most of commands from master
	wr := nullWriter{}

	switch cmd {
	//single_value
	case "SET":
		return state, handleSet(args[1:], wr), true
	case "INCR":
		return state, handleIncr(args[1:], wr), true

	//stream
	case "XADD":
		return state, handleXadd(args[1:], wr), true

	//list
	case "RPUSH":
		return state, handleRpush(args[1:], wr), true
	case "LPUSH":
		return state, handleLpush(args[1:], wr), true
	case "LPOP":
		return state, handlLpop(args[1:], wr), true
	case "BLPOP":
		return state, handlBlpop(args[1:], wr), true

	//replication
	case "REPLCONF":
		return state, handleReplconfAsReplica(args[1:], masterConn, state), false

	default:
		//just drop
		return state, nil, false
	}

}

func handleReplconfAsReplica(args []string, wr io.Writer, state clientState) error {
	if args[0] == "GETACK" && args[1] == "*" {
		//replconf is 37 bytes
		return marshalArrayOfBulkStrings([]string{"REPLCONF", "ACK", strconv.Itoa(state.bytesGot - 37)}, wr)
	} else {
		//just drop
		return nil
	}
}
