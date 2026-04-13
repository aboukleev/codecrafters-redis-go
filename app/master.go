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

var replicaCons []io.Writer
var replicaConsMutex sync.Mutex

func handleConnectionAsMaster(conn net.Conn) {
	fmt.Println("Connection opened", conn.RemoteAddr().String())
	defer func() {
		conn.Close()
		fmt.Println("Connection closed: ", conn.RemoteAddr().String())
	}()

	handleConnection(conn, conn.RemoteAddr().String())
}

func resendCommandToReplicas(args []string, stateChanged bool) {
	replicaConsMutex.Lock()
	if stateChanged {
		fmt.Println("Master state changed. Sending to replicas", fmt.Sprintf("%v", replicaCons))
		toRemove := make([]io.Writer, 0)
		for _, r := range replicaCons {
			err := marshalArrayOfBulkStrings(args, r)
			if err != nil {
				fmt.Println("Error replicating changes to replica", err.Error())
				toRemove = append(toRemove, r)
			}
			fmt.Fprintf(os.Stdout, "Sent command to replica: %v\n", args)
		}
		if len(toRemove) > 0 {
			newReplicaCons := make([]io.Writer, 0)
			for _, r := range replicaCons {
				toLeave := !slices.Contains(toRemove, r)
				if toLeave {
					newReplicaCons = append(newReplicaCons, r)
				}
			}
			replicaCons = newReplicaCons
		}
	} else {
		fmt.Println("Master state not changed. Not sending to replicas")
	}
	replicaConsMutex.Unlock()
}

func handlePsync(args []string, wr io.Writer) error {
	if err := marshalSimpleString("FULLRESYNC 8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb 0", wr); err != nil {
		return err
	}
	rdb, err := hex.DecodeString("524544495330303131fa0972656469732d76657205372e32" +
		"2e30fa0a72656469732d62697473c040fa056374696d65c26d08bc65fa08757365642d6d656dc" +
		"2b0c41000fa08616f662d62617365c000fff06e3bfec0ff5aa2")
	if err != nil {
		return err
	}
	fmt.Println("RDB length: ", len(rdb))
	fmt.Println("Sending rdb to replica")
	if err := marshalRdb(rdb, wr); err != nil {
		return err
	}
	fmt.Println("Sent rdb to replica")
	replicaConsMutex.Lock()
	replicaCons = append(replicaCons, wr)
	defer replicaConsMutex.Unlock()
	return nil
}

func handleWait(args []string, wr io.Writer) error {
	return marshalInt(len(replicaCons), wr)
}
