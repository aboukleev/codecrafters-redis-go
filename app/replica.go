package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

type readerNullWriter struct {
	conn net.Conn
}

func (n readerNullWriter) Read(p []byte) (int, error) { return n.conn.Read(p) }

func (readerNullWriter) Write(p []byte) (int, error) { return len(p), nil }

func (n readerNullWriter) Close() error { return n.conn.Close() }

var masterConnection net.Conn

func startReplica(replicaArg string, replicaPort int) error {
	if replicaArg != "" {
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
		fmt.Println("Connected to master: ", masterHost, masterPort)

		if _, err = sendRequest(masterConn, "PING"); err != nil {
			return err
		}
		if _, err := sendRequest(masterConn, "REPLCONF", "listening-port", strconv.Itoa(replicaPort)); err != nil {
			return err
		}
		if _, err := sendRequest(masterConn, "REPLCONF", "capa", "psync2"); err != nil {
			return err
		}
		if _, err := sendRequest(masterConn, "PSYNC", "?", "-1"); err != nil {
			return err
		}
		fmt.Println("Connection to master opened.")

		receiveRdb(bufio.NewReader(masterConn))
		masterConnection = masterConn
		go handleConnectionAsReplica(readerNullWriter{masterConn})
		return nil
	} else {
		return nil
	}
}

func handleConnectionAsReplica(conn readerNullWriter) {
	defer func() {
		conn.Close()
		println("Connection to master closed: ", conn.conn.RemoteAddr().String())
	}()

	//replica does not repond to master
	handleConnection(conn, nil)
}
