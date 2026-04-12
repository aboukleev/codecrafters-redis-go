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
)

type nullWriter struct {
}

func (nullWriter) Write(p []byte) (int, error) { return len(p), nil }

func startReplica(replicaArg string, replicaPort int) error {
	if replicaArg != "" {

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
		fmt.Println("Connected to master: ", masterHost, masterPort)

		r := bufio.NewReader(masterConn)

		if _, err = sendRequest(r, masterConn, "PING"); err != nil {
			return err
		}
		if _, err := sendRequest(r, masterConn, "REPLCONF", "listening-port", strconv.Itoa(replicaPort)); err != nil {
			return err
		}
		if _, err := sendRequest(r, masterConn, "REPLCONF", "capa", "psync2"); err != nil {
			return err
		}
		if _, err := sendRequest(r, masterConn, "PSYNC", "?", "-1"); err != nil {
			return err
		}
		if err := receiveRdb(r); err != nil {
			return err
		}

		go handleConnectionAsReplica(r, masterConn)

		return nil
	} else {
		return nil
	}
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
		state, err = handleRequest(state, r, nullWriter{}, conn, conn.RemoteAddr().String())
		if err == io.EOF {
			return err
		}
		if err != nil {
			fmt.Printf("Error on master request %v\n", err)
			return err
		}

	}
}
