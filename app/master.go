package main

import (
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"
)

type replicaConnection struct {
	replCl   *client
	replLock *sync.Mutex
}

var replicaCons []replicaConnection
var replicaConsMutex sync.Mutex

func init() {
	replconf.register()
	psync.register()
	wait.register()
}

func resendCommandToReplicas(m msg, res result, cl *client) {
	if !res.storeWritten {
		return
	}
	fmt.Printf("%s. State changed. Replicating.\n", cl)
	toRemove := make([]replicaConnection, 0)
	for _, r := range replicaCons {
		n, err := marshalArrayOfBulkStrings(m.val.([]string), r.replCl.conn)
		if err != nil {
			fmt.Printf("%v. Error  replicating to  %v\n. Error: %v. Replica will be removed.\n", cl, r.replCl, err.Error())
			toRemove = append(toRemove, r)
		} else {
			fmt.Printf("%v. Replicated changes to %v\n", cl, r.replCl)
		}
		r.replCl.outBytes += n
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

var wait = command{
	name: "WAIT",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "WAIT", "<num of replicas>", "<wait(millis)>"); err != nil {
			return result{}, err
		}
		maxReplicas, err := strconv.Atoi(args[0])
		if err != nil {
			return result{}, err
		}
		waitMillis, err := strconv.Atoi(args[1])
		if err != nil {
			return result{}, err
		}
		endTime := time.Now().Add(time.Duration(waitMillis * int(time.Millisecond)))

		fmt.Printf("%v. Starting waiting. %v\n", cl, time.Now())

		ct := 0
		for i := range replicaCons {
			ready, err := awaitReplicaSync(replicaCons[i], endTime)
			if err != nil {
				fmt.Printf("%v. Error waiting replica sync. %v\n", cl, err)
			}
			if ready {
				ct++
			}
			if ct >= maxReplicas || time.Now().After(endTime) {
				break
			}
		}

		return result{msg{INT_T, ct, 0}, false, nil}, nil
	}}

func awaitReplicaSync(replica replicaConnection, endTime time.Time) (bool, error) {

	fmt.Printf("%v. Waiting full sync for replica\n", replica.replCl)

	for time.Now().Before(endTime) {
		res, err := sendRequestInterruptibly(replica.replCl, time.Until(endTime), "REPLCONF", "GETACK", "*")
		if err != nil {
			return false, err
		}
		if val, ok := res.val.([]string); ok {
			gotBytes, err := strconv.Atoi(val[2])
			if err != nil {
				return false, err
			}
			if gotBytes >= replica.replCl.outBytes {
				fmt.Printf("%v. Replica is fully synced.\n", replica.replCl)
				return true, nil
			}
		} else {
			fmt.Printf("%v. Bad response from replica.\n", replica.replCl)
		}
		time.Sleep(10 * time.Millisecond)
	}

	fmt.Printf("%v. Timeout waiting full sync replica\n", replica.replCl)
	return false, nil
}

var wait1 = command{
	name: "WAIT",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "WAIT", "<num of replicas>", "<wait(millis)>"); err != nil {
			return result{}, err
		}
		maxReplicas, err := strconv.Atoi(args[0])
		if err != nil {
			return result{}, err
		}
		waitMillis, err := strconv.Atoi(args[1])
		if err != nil {
			return result{}, err
		}
		endTime := time.Now().Add(time.Duration(waitMillis * int(time.Millisecond)))
		timeout := time.After(time.Duration(waitMillis * int(time.Millisecond)))
		fmt.Printf("%v. Starting waiting. %v\n", cl, time.Now())

		ch := make(chan string, len(replicaCons))
		stopch := make(chan string)
		for i := range replicaCons {
			go awaitReplica(replicaCons[i], ch, stopch, endTime)
		}
		ct := 0

	Out:
		for {
			if ct >= maxReplicas {
				break
			}
			select {
			case <-ch:
				fmt.Printf("%v. Replica processed all messages\n", cl)
				ct++
			case <-timeout:
				fmt.Printf("%v. Timeout waiting for replicas. %v\n", cl, time.Now())
				close(stopch)
				break Out
			}
		}
		return result{msg{INT_T, ct, 0}, false, nil}, nil
	}}

func awaitReplica(replica replicaConnection, ch chan string, stopch chan string, endTime time.Time) {

	fmt.Printf("%v. Waiting for replica\n", replica.replCl)

	for {
		res, err := sendRequestInterruptibly(replica.replCl, time.Until(endTime), "REPLCONF", "GETACK", "*")
		if err != nil {
			fmt.Printf("Error requesting replica %v \n", err)
			break
		}

		if val, ok := res.val.([]string); ok {
			gotBytes, err := strconv.Atoi(val[2])
			if err != nil {
				fmt.Printf("%v. Replica response error %v \n", replica.replCl, err)
				break
			}
			fmt.Printf("%v. Replica processed %d bytes.\n", replica.replCl, gotBytes)
			if gotBytes >= replica.replCl.outBytes {
				select {
				case ch <- "got":
				default:
				}
				return
			}

			if time.Now().After(endTime) {
				return
			}

		}
		time.Sleep(10 * time.Millisecond)
	}
}

var psync = command{
	name: "PSYNC",
	handler: func(cl *client, m msg) (result, error) {
		if _, err := marshalSimpleString("FULLRESYNC 8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb 0", cl.conn); err != nil {
			return result{}, err
		}
		rdb, err := hex.DecodeString("524544495330303131fa0972656469732d76657205372e32" +
			"2e30fa0a72656469732d62697473c040fa056374696d65c26d08bc65fa08757365642d6d656dc" +
			"2b0c41000fa08616f662d62617365c000fff06e3bfec0ff5aa2")
		if err != nil {
			return result{}, err
		}
		fmt.Printf("%v. Sending rdb\n", cl)
		if _, err := marshalRdb(rdb, cl.conn); err != nil {
			return result{}, err
		}
		fmt.Printf("%v. Sent rdb\n", cl)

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
			rc := replicaConnection{cl, &sync.Mutex{}}
			replicaConsMutex.Lock()
			replicaCons = append(replicaCons, rc)
			fmt.Printf("%v. Client added as replica.\n", cl)
			replicaConsMutex.Unlock()
			cl.role = REPLICA
		}
		if args[0] == "GETACK" && args[1] == "*" && cl.role == MASTER {
			//replconf is 37 bytes
			return result{msg{ARR_STRING_T, []string{"REPLCONF", "ACK", strconv.Itoa(cl.inBytes)}, 0}, false, nil}, nil
		}

		return result{msg{STRING_T, "OK", 0}, false, nil}, nil
	}}
