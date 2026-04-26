package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"slices"
	"strconv"
	"sync"
	"time"
)

type replicaConnection struct {
	replicaAddress string
	replConnection net.Conn
	replLock       *sync.Mutex
}

var replicaCons []replicaConnection
var replicaConsMutex sync.Mutex

func init() {
	replconf.register()
	psync.register()
}

func resendCommandToReplicas(m msg, res result, cl *client) {
	if !res.storeWritten {
		return
	}
	fmt.Printf("%s. State changed. Replicating.\n", cl)
	toRemove := make([]replicaConnection, 0)
	for _, r := range replicaCons {
		_, err := marshalArrayOfBulkStrings(m.val.([]string), r.replConnection)
		if err != nil {
			fmt.Printf("%s. Error  replicating to  %v\n. Error: %v. Replica will be removed.\n", cl, r, err.Error())
			toRemove = append(toRemove, r)
		} else {
			fmt.Printf("%s. Replicated to %v\n", cl, r)
		}
	}
	if len(toRemove) > 0 {
		replicaConsMutex.Lock()
		newReplicaCons := make([]replicaConnection, 0)
		for _, r := range replicaCons {
			toLeave := !slices.Contains(toRemove, r)
			if toLeave {
				newReplicaCons = append(newReplicaCons, r)
			}
		}
		replicaCons = newReplicaCons
		replicaConsMutex.Unlock()
	}
}

func handleWait(st clientState, args []string, wr io.Writer) (int, error) {
	if err := validateNumOfArgs(args, "WAIT", "<num of replicas>", "<wait(millis)>"); err != nil {
		return 0, err
	}
	maxReplicas, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, err
	}
	waitMillis, err := strconv.Atoi(args[1])
	if err != nil {
		return 0, err
	}
	endTime := time.Now().Add(time.Duration(waitMillis) * time.Millisecond)

	ch := make(chan string)
	stopch := make(chan string)
	for i := range replicaCons {
		go awaitReplica(st.conId, replicaCons[i], ch, stopch, endTime)
	}
	ct := 0
	timeout := time.After(time.Duration(waitMillis) * time.Millisecond)
	fmt.Printf("%s. Starting waiting for replicas till. %v\n", st.conId, time.Now())

Out:
	for {
		if ct >= maxReplicas {
			break
		}
		select {
		case <-ch:
			ct++
		case <-timeout:
			fmt.Printf("%s. Timeout waiting for replicas. %v\n", st.conId, time.Now())
			close(stopch)
			break Out
		}
	}
	return marshalInt(ct, wr)
}

func awaitReplica(conId string, replica replicaConnection, ch chan string, stopch chan string, endTime time.Time) {
	replica.replLock.Lock()
	defer replica.replLock.Unlock()

	fmt.Printf("%s. Waiting for replica %s\n", conId, replica.replicaAddress)
	r := bufio.NewReader(replica.replConnection)

	for {

		select {
		case _, ok := <-stopch:
			if !ok {
				return
			}
		default:
		}

		replica.replConnection.SetReadDeadline(time.Now().Add(1000 * time.Millisecond))
		res, err := sendRequest(conId, r, replica.replConnection, "REPLCONF", "GETACK", "*")

		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			continue
		}
		if err != nil {
			fmt.Printf("Error requesting replica %v \n", err)
			break
		}
		gotBytes, err := strconv.Atoi(res[2])
		if err != nil {
			fmt.Printf("Replica response error%v \n", err)
			break
		}
		if gotBytes >= 0 {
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

var psync = command{
	name: "PSYNC",
	handler: func(cl *client, m msg) (result, error) {
		cl.role = REPLICA
		if _, err := marshalSimpleString("FULLRESYNC 8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb 0", cl.conn); err != nil {
			return result{}, err
		}
		rdb, err := hex.DecodeString("524544495330303131fa0972656469732d76657205372e32" +
			"2e30fa0a72656469732d62697473c040fa056374696d65c26d08bc65fa08757365642d6d656dc" +
			"2b0c41000fa08616f662d62617365c000fff06e3bfec0ff5aa2")
		if err != nil {
			return result{}, err
		}
		fmt.Printf("%s. Sending rdb to replica\n", cl)
		if _, err := marshalRdb(rdb, cl.conn); err != nil {
			return result{}, err
		}
		fmt.Printf("%s. Sent rdb to replica\n", cl)

		return result{msg{DO_NOT_MARSHAL_T, nil, 0}, false, nil}, nil
	}}

var replconf = command{
	name: "REPLCONF",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if args[0] == "listening-port" {
			if err := validateNumOfArgs(args, "REPLCONF", "listening-port", "<port>"); err != nil {
				return result{}, err
			}
			if tcp, ok := cl.conn.RemoteAddr().(*net.TCPAddr); ok {
				rc := replicaConnection{tcp.IP.String() + ":" + args[1], cl.conn, &sync.Mutex{}}
				replicaConsMutex.Lock()
				replicaCons = append(replicaCons, rc)
				fmt.Printf("%s. Added replica: %v\n", cl, rc)
				replicaConsMutex.Unlock()
			}
		}
		if args[0] == "GETACK" && args[1] == "*" {
			//replconf is 37 bytes
			return result{msg{ARR_STRING_T, []string{"REPLCONF", "ACK", strconv.Itoa(replicaState.bytesGot)}, 0}, false, nil}, nil
		}

		return result{msg{STRING_T, "OK", 0}, false, nil}, nil
	}}
