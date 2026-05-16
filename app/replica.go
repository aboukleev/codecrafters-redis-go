package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

var masterCl *client

func startReplica(replicaArg string, replicaPort int) error {

	hp := strings.Split(replicaArg, " ")
	if len(hp) < 2 {
		return errors.New("ERR Cannot parse host port in --replicaof flag")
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
	fmt.Printf("%v. Opened.\n", masterCl)

	masterCl = &client{
		masterConn,
		bufio.NewReader(masterConn),
		MASTER,
		transaction{},
		0,
		0,
		make(chan msg),
		&sync.Mutex{},
		false,
		users["default"],
		authenticatedByDefault(),
	}

	go handleConnection(masterCl)

	err = handshakeWithMaster(masterCl, replicaPort)
	if err != nil {
		return err
	}

	return nil
}

func handshakeWithMaster(cl *client, replicaPort int) error {
	fmt.Printf("%s. Handshake with master started.\n", cl)
	timeout := time.Duration(60 * time.Second)
	if _, err := sendRequest(cl, timeout, "PING"); err != nil {
		return err
	}
	if _, err := sendRequest(cl, timeout, "REPLCONF", "listening-port", strconv.Itoa(replicaPort)); err != nil {
		return err
	}
	if _, err := sendRequest(cl, timeout, "REPLCONF", "capa", "psync2"); err != nil {
		return err
	}
	if _, err := sendRequest(cl, timeout, "PSYNC", "?", "-1"); err != nil {
		return err
	}
	fmt.Printf("%s. Handshake with master finished.\n", cl)
	return nil
}
