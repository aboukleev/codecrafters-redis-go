package main

import (
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"sync"
)

var replicaCons []io.ReadWriter
var replicaConsMutex sync.Mutex

func handleConnectionAsMaster(conn net.Conn) {
	fmt.Println("Connection opened", conn.RemoteAddr().String())
	defer func() {
		conn.Close()
		println("Connection closed: ", conn.RemoteAddr().String())
	}()

	handleConnection(conn, conn.RemoteAddr().String())
}

func resendCommandToReplicas(args []string, stateChanged bool) {
	if stateChanged {
		println("Master state changed. Sending to replicas", fmt.Sprintf("%v", replicaCons))
		toRemove := make([]io.ReadWriter, 0)
		for _, r := range replicaCons {
			err := marshalArrayOfBulkStrings(args, r)
			if err != nil {
				println("Error replicating changes to replica", err.Error())
				toRemove = append(toRemove, r)
			}
			fmt.Fprintf(os.Stdout, "Sent command to replica: %v\n", args)
		}
		if len(toRemove) > 0 {
			replicaConsMutex.Lock()
			newReplicaCons := make([]io.ReadWriter, 0)
			for _, r := range replicaCons {
				toLeave := !slices.Contains(toRemove, r)
				if toLeave {
					newReplicaCons = append(newReplicaCons, r)
				}
			}
			replicaCons = newReplicaCons
			replicaConsMutex.Unlock()
		}
	} else {
		println("Master state not changed. Not sending to replicas")
	}
}

func handlePsync(args []string, conn io.ReadWriter) error {
	if err := marshalSimpleString("FULLRESYNC 8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb 0", conn); err != nil {
		return err
	}
	rdb, err := hex.DecodeString("524544495330303131fa0972656469732d76657205372e32" +
		"2e30fa0a72656469732d62697473c040fa056374696d65c26d08bc65fa08757365642d6d656dc" +
		"2b0c41000fa08616f662d62617365c000fff06e3bfec0ff5aa2")
	println("RDB length: ", len(rdb))
	if err != nil {
		return err
	}
	println("Sending rdb to replica")
	if err := marshalRdb(rdb, conn); err != nil {
		return err
	}
	println("Sent rdb to replica")
	replicaConsMutex.Lock()
	defer replicaConsMutex.Unlock()
	replicaCons = append(replicaCons, conn)
	return nil
}
