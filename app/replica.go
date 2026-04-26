package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
)

var masterHost string
var masterPort int
var readyLock sync.Mutex
var replicaState clientState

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
	go handleConnection(masterConn, MASTER)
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
