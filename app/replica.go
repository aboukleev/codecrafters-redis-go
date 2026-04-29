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

var readyLock sync.Mutex
var masterCl *client

func startReplica(replicaArg string, replicaPort int) error {

	readyLock.Lock()
	defer readyLock.Unlock()

	hp := strings.Split(replicaArg, " ")
	if len(hp) < 2 {
		return errors.New("Cannot parse host port in --replicaof flag")
	}
	masterHost := hp[0]
	mp, err := strconv.Atoi(hp[1])
	if err != nil {
		return err
	}
	masterPort := mp
	masterConn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", masterHost, masterPort))
	if err != nil {
		return err
	}

	masterCl = &client{
		masterConn,
		bufio.NewReader(masterConn),
		WAIT_REQUEST,
		MASTER,
		transaction{},
		0,
		0,
		make(chan msg, 1),
	}

	fmt.Printf("%v. Opened.", masterCl)

	err = handshakeWithMaster(masterCl, replicaPort)
	if err != nil {
		return err
	}
	go handleConnection(masterCl)
	return nil
}

func handshakeWithMaster(cl *client, replicaPort int) error {
	fmt.Printf("%s. Handshake with master started.\n", cl)
	if _, err := sendRequest(cl, "PING"); err != nil {
		return err
	}
	if _, err := sendRequest(cl, "REPLCONF", "listening-port", strconv.Itoa(replicaPort)); err != nil {
		return err
	}
	if _, err := sendRequest(cl, "REPLCONF", "capa", "psync2"); err != nil {
		return err
	}
	if _, err := sendRequest(cl, "PSYNC", "?", "-1"); err != nil {
		return err
	}
	if err := receiveRdb(cl.r); err != nil {
		return err
	}
	fmt.Printf("%s. Handshake with master finished.\n", cl)
	return nil
}
