package main

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var replicaCons []io.ReadWriter
var replicaConsMutex sync.Mutex
var replicaLock sync.Mutex
var sentBytes atomic.Int64

func handleConnectionAsMaster(conn net.Conn) (err error) {
	conId := conn.RemoteAddr().String() + "->" + conn.LocalAddr().String()
	fmt.Printf("Master con: %s. Opened\n", conId)
	defer func() {
		conn.Close()
		fmt.Printf("Master con: %s. Closed\n", conId)
	}()

	state := clientState{}
	r := bufio.NewReader(conn)
	for {

		replicaLock.Lock()
		replicaLock.Unlock()

		state, err = handleRequestAsMaster(state, r, conn, conId)
		if err != nil {
			fmt.Printf("Master con: %s. Error processing requests: %v.\n", conId, err)
			return err
		}
	}
}

func handleRequestAsMaster(st clientState, r *bufio.Reader, wr io.ReadWriter, conId string) (clientState, error) {
	fmt.Printf("Master con: %s. Got request.\n", conId)
	st.conId = conId
	args, gotBytes, err := parse(r)

	if err == io.EOF {
		return st, err
	}

	if err != nil {
		fmt.Printf("Master con: %s. Error parsing request: %v.\n", conId, err)
		if err := marshalError(err, wr); err != nil {
			return st, err
		}
		return st, nil
	}

	st.bytesGot += gotBytes

	fmt.Printf("Master con: %s. Processing request: %v. In trans: %v. Bytes:%d.\n", conId, args, st.inTrans, gotBytes)
	if st.inTrans {
		st, err = handleTransaction(args, wr, st)
		if err != nil {
			fmt.Printf("Master con: %s. Error processing trans: %v\n", conId, err)
			if err := marshalError(err, wr); err != nil {
				return st, err
			}
		}
		return st, nil
	}

	s, err, stateChanged := handleCommandAsMaster(args, wr, st)
	resendCommandToReplicas(args, stateChanged, s)
	st = s

	if err != nil {
		fmt.Printf("Master con: %s. Request: %v. Error processing: %v.\n", conId, args, err)
		if err := marshalError(err, wr); err != nil {
			return st, err
		}
	}

	fmt.Printf("Master con: %s. Request: %v. Processed.\n", conId, args)
	return st, nil
}

func resendCommandToReplicas(args []string, stateChanged bool, st clientState) {
	if stateChanged {
		fmt.Printf("Master con: %s. State changed. Replicating.\n", st.conId)
		toRemove := make([]io.ReadWriter, 0)
		for _, r := range replicaCons {
			err := marshalArrayOfBulkStrings(args, r)
			if err != nil {
				fmt.Printf("Master con: %s. Error replicating: %v\n", st.conId, err.Error())
				toRemove = append(toRemove, r)
			}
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
	}
}

func handleCommandAsMaster(args []string, wr io.ReadWriter, state clientState) (clientState, error, bool) {
	cmd := strings.ToUpper(args[0])

	switch cmd {
	//single_value
	case "SET":
		return state, handleSet(args[1:], wr), true
	case "GET":
		return state, handleGet(args[1:], wr), false
	case "INCR":
		return state, handleIncr(args[1:], wr), true

	//stream
	case "XADD":
		return state, handleXadd(args[1:], wr), true
	case "XRANGE":
		return state, handleXrange(args[1:], wr), false
	case "XREAD":
		return state, handleXread(args[1:], wr), false

	//list
	case "RPUSH":
		return state, handleRpush(args[1:], wr), true
	case "LPUSH":
		return state, handleLpush(args[1:], wr), true
	case "LRANGE":
		return state, handlLrange(args[1:], wr), false
	case "LLEN":
		return state, handlLlen(args[1:], wr), false
	case "LPOP":
		return state, handlLpop(args[1:], wr), true
	case "BLPOP":
		return state, handlBlpop(args[1:], wr), true

	//service
	case "PING":
		return state, handlePing(wr), false
	case "ECHO":
		return state, handleEcho(args[1:], wr), false
	case "TYPE":
		return state, handleType(args[1:], wr), false
	case "INFO":
		return state, handleInfo(args[1:], wr), false
	case "PSYNC":
		return state, handlePsync(args[1:], wr, state), false

	//transaction
	case "MULTI":
		s, err := handleMulti(args[1:], wr, state)
		return s, err, false
	case "EXEC":
		s, err := handleExec(args[1:], wr, state)
		return s, err, false
	case "DISCARD":
		s, err := handleDiscard(args[1:], wr, state)
		return s, err, false

	//replication
	case "REPLCONF":
		return state, handleReplconfAsMaster(args[1:], wr), false
	case "WAIT":
		return state, handleWait(args[1:], wr), false

	default:
		return state, errors.New("Bad command"), false
	}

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

func handlePsync(args []string, con io.ReadWriter, state clientState) error {
	if err := marshalSimpleString("FULLRESYNC 8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb 0", con); err != nil {
		return err
	}
	rdb, err := hex.DecodeString("524544495330303131fa0972656469732d76657205372e32" +
		"2e30fa0a72656469732d62697473c040fa056374696d65c26d08bc65fa08757365642d6d656dc" +
		"2b0c41000fa08616f662d62617365c000fff06e3bfec0ff5aa2")
	if err != nil {
		return err
	}
	fmt.Printf("Master conn: %s. Sending rdb to replica\n", state.conId)
	if err := marshalRdb(rdb, con); err != nil {
		return err
	}
	fmt.Printf("Master conn: %s. Sent rdb to replica\n", state.conId)
	replicaConsMutex.Lock()
	replicaCons = append(replicaCons, con)
	defer replicaConsMutex.Unlock()
	return nil
}

func handleReplconfAsMaster(args []string, wr io.Writer) error {
	return marshalSimpleString("OK", wr)
}
