package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

var replicaCons []io.ReadWriter
var replicaConsMutex sync.Mutex
var sentBytes atomic.Int64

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
		toRemove := make([]io.ReadWriter, 0)
		for _, r := range replicaCons {
			err := marshalArrayOfBulkStrings(args, r)
			if err != nil {
				fmt.Println("Error replicating changes to replica", err.Error())
				toRemove = append(toRemove, r)
			}
			fmt.Fprintf(os.Stdout, "Sent command to replica: %v\n", args)
		}
		if len(toRemove) > 0 {
			newReplicaCons := make([]io.ReadWriter, 0)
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

func handlePsync(args []string, con io.ReadWriter) error {
	if err := marshalSimpleString("FULLRESYNC 8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb 0", con); err != nil {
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
	if err := marshalRdb(rdb, con); err != nil {
		return err
	}
	fmt.Println("Sent rdb to replica")
	replicaConsMutex.Lock()
	replicaCons = append(replicaCons, con)
	defer replicaConsMutex.Unlock()
	return nil
}

func handleWait(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "WAIT", "<num of replicas>", "<wait(millis)>"); err != nil {
		return err
	}
	maxReplicas, err := strconv.Atoi(args[0])
	if err != nil {
		return err
	}
	waitMillis, err := strconv.Atoi(args[1])
	if err != nil {
		return err
	}
	endTime := time.Now().Add(time.Duration(waitMillis) * time.Millisecond)

	ch := make(chan string)
	defer close(ch)
	stopch := make(chan string)
	for i := range replicaCons {
		go awaitReplica(replicaCons[i], ch, stopch, endTime)
	}
	ct := 0
	timeout := time.After(time.Duration(waitMillis) * time.Millisecond)
	for {
		if ct >= maxReplicas {
			break
		}
		select {
		case <-ch:
			ct++
		case <-timeout:
			close(stopch)
			break
		}
	}
	return marshalInt(ct, wr)
}

func awaitReplica(conn io.ReadWriter, ch chan string, stopch chan string, endTime time.Time) {
	for {
		if _, ok := <-stopch; !ok {
			break
		}

		res, err := sendRequest(bufio.NewReader(conn), conn, "REPLCONF", "GET", "*")
		if err != nil {
			fmt.Printf("Error requesting replica %v \n", err)
			break
		}
		gotBytes, err := strconv.Atoi(res[2])
		if err != nil {
			fmt.Printf("Replica response error%v \n", err)
			break
		}
		if gotBytes >= 100 {
			select {
			case ch <- "got":
			default:
			}
			return
		}
		if time.Now().After(endTime) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}

}
