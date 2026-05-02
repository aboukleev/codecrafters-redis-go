package main

import (
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

type replicaConnection struct {
	replCl   *client
	replLock *sync.Mutex
}

var replicaCons []replicaConnection
var replicaConsMutex sync.Mutex

var counter int64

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
			fmt.Printf("%v. Replicated changes to %v. %d bytes \n", cl, r.replCl, n)
		}
		r.replCl.outBytes = r.replCl.outBytes + n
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
		fmt.Printf("Start time %v\n", time.Now())
		fmt.Printf("End time %v\n", endTime)

		fmt.Printf("%v. Starting waiting. %v\n", cl, time.Now())

		readyChan := make(chan bool, max(maxReplicas, len(replicaCons)))
		for i := range replicaCons {
			go awaitReplicaSync(replicaCons[i], endTime, readyChan)
		}

		ct := 0
		atomic.StoreInt64(&counter, 0)
		for ct < min(maxReplicas, len(replicaCons)) && time.Now().Before(endTime) {
			select {
			case ready := <-readyChan:
				fmt.Printf("Got %v from channel at %v\n", ready, time.Now())
				if ready {
					ct++
				}
			default:
			}
			if atomic.LoadInt64(&counter) >= int64(min(maxReplicas, len(replicaCons))) {
				break
			}
		}

		return result{msg{INT_T, int(atomic.LoadInt64(&counter)), 0}, false, nil}, nil
	}}

func awaitReplicaSync(replica replicaConnection, endTime time.Time, readyChan chan bool) {

	fmt.Printf("%v. Waiting full sync for replica at %v\n", replica.replCl, time.Now())

	for time.Now().Before(endTime) {
		replica.replCl.state = WAIT_REQUEST
		res, err := sendRequestInterruptibly(replica.replCl, time.Until(endTime), "REPLCONF", "GETACK", "*")
		if err != nil {
			fmt.Printf("%v. Error getting replica response: %v\n", replica.replCl, err)
			readyChan <- false
			return
		}
		if val, ok := res.val.([]string); ok {
			gotBytes, err := strconv.Atoi(val[2])
			if err != nil {
				fmt.Printf("%v. Error getting replica response: %v\n", replica.replCl, err)
				readyChan <- false
				return
			}
			//replconf get * = 37 bytes
			if gotBytes+37 >= replica.replCl.outBytes {
				fmt.Printf("%v. Replica is fully synced at %v.\n", replica.replCl, time.Now())
				//readyChan <- true
				atomic.AddInt64(&counter, 1)
				fmt.Printf("%v. Sent to channel at %v\n", replica.replCl, time.Now())
				return
			}
		} else {
			fmt.Printf("%v. Bad response from replica %v.\n", replica.replCl, res.val)
		}
		time.Sleep(10 * time.Millisecond)
	}

	fmt.Printf("%v. Timeout waiting full sync replica\n", replica.replCl)
	readyChan <- false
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
		if args[0] == "GETACK" && args[1] == "*" && cl.role == MASTER && !paused {
			//replconf is 37 bytes
			return result{msg{ARR_STRING_T, []string{"REPLCONF", "ACK", strconv.Itoa(cl.inBytes - 37)}, 0},
				false, nil}, nil
		}

		if args[0] == "GETACK" && args[1] == "*" && cl.role == MASTER && paused {
			return result{msg{DO_NOT_MARSHAL_T, nil, 0}, false, nil}, nil
		}

		return result{msg{STRING_T, "OK", 0}, false, nil}, nil
	}}
