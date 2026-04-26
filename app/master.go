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
	"time"
)

type replicaConnection struct {
	replicaAddress string
	replConnection net.Conn
	replLock       *sync.Mutex
}

var replicaCons []replicaConnection
var replicaConsMutex sync.Mutex

func handleConnectionAsMaster(conn net.Conn) (err error) {
	conId := "Master conn: " + conn.RemoteAddr().String() + "->" + conn.LocalAddr().String()
	fmt.Printf("%s. Opened\n", conId)
	defer func() {
		conn.Close()
		fmt.Printf("%s. Closed\n", conId)
	}()

	state := clientState{}
	r := bufio.NewReader(conn)

	var replicaLock *sync.Mutex
	defer func() {
		if replicaLock != nil {
			replicaLock.Unlock()
		}
	}()

	for {
		for i := range replicaCons {
			if replicaCons[i].replConnection.RemoteAddr().String() == conn.RemoteAddr().String() {
				replicaLock = replicaCons[i].replLock
			}
		}
		if replicaLock != nil {
			replicaLock.Lock()
		}
		state, err = handleRequestAsMaster(state, r, conn, conId)
		if err != nil {
			fmt.Printf("%s. Error processing requests: %v.\n", conId, err)
			return err
		}
		if replicaLock != nil {
			replicaLock.Unlock()
		}
	}
}

func handleRequestAsMaster(st clientState, r *bufio.Reader, wr net.Conn, conId string) (clientState, error) {

	wr.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	st.conId = conId
	args, gotBytes, err := parse(r)

	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		return st, nil
	}

	if err == io.EOF {
		return st, err
	}

	if err != nil {
		fmt.Printf("%s. Error parsing request: %v.\n", conId, err)
		if _, err := marshalError(err, wr); err != nil {
			return st, err
		}
		return st, nil
	}

	fmt.Printf("%s. Processing request: %v. In trans: %v. Bytes:%d.\n", conId, args, st.inTrans, gotBytes)
	if st.inTrans {
		st, err = handleTransaction(args, wr, st)
		if err != nil {
			fmt.Printf("%s. Error processing trans: %v\n", conId, err)
			if _, err := marshalError(err, wr); err != nil {
				return st, err
			}
		}
		return st, nil
	}

	s, err, stateChanged := handleCommandAsMaster(args, wr, st)
	st = s
	if err != nil {
		fmt.Printf("%s. Request: %v. Error processing: %v.\n", conId, args, err)
		if _, err := marshalError(err, wr); err != nil {
			return st, err
		}
	} else {
		fmt.Printf("%s. Request: %v. Processed.\n", conId, args)
		st.bytesGot += gotBytes
		resendCommandToReplicas(args, stateChanged, s)
	}

	return st, nil
}

func resendCommandToReplicas(args []string, stateChanged bool, st clientState) {
	if stateChanged {
		fmt.Printf("%s. State changed. Replicating.\n", st.conId)
		toRemove := make([]replicaConnection, 0)
		for _, r := range replicaCons {
			_, err := marshalArrayOfBulkStrings(args, r.replConnection)
			if err != nil {
				fmt.Printf("%s. Error  replicating to  %v\n. Error: %v. Replica will be removed.\n", st.conId, r, err.Error())
				toRemove = append(toRemove, r)
			} else {
				fmt.Printf("%s. Replicated to %v\n", st.conId, r)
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
}

func handleCommandAsMaster(args []string, wr net.Conn, state clientState) (clientState, error, bool) {
	cmd := strings.ToUpper(args[0])

	switch cmd {
	//single_value
	/* case "SET":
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
		return state, handleReplconf(args[1:], wr, state), false
	case "WAIT":
		return state, handleWait(state, args[1:], wr), false */

	default:
		return state, errors.New("Bad command"), false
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

func handlePsync(args []string, con io.ReadWriter, state clientState) error {
	if _, err := marshalSimpleString("FULLRESYNC 8371b4fb1155b71f4a04d3e1bc3e18c4a990aeeb 0", con); err != nil {
		return err
	}
	rdb, err := hex.DecodeString("524544495330303131fa0972656469732d76657205372e32" +
		"2e30fa0a72656469732d62697473c040fa056374696d65c26d08bc65fa08757365642d6d656dc" +
		"2b0c41000fa08616f662d62617365c000fff06e3bfec0ff5aa2")
	if err != nil {
		return err
	}
	fmt.Printf("%s. Sending rdb to replica\n", state.conId)
	if _, err := marshalRdb(rdb, con); err != nil {
		return err
	}
	fmt.Printf("%s. Sent rdb to replica\n", state.conId)

	return nil
}

func handleReplconf(args []string, conn net.Conn, state clientState) (int, error) {
	if args[0] == "listening-port" {
		if err := validateNumOfArgs(args, "REPLCONF", "listening-port", "<port>"); err != nil {
			return 0, err
		}
		if tcp, ok := conn.RemoteAddr().(*net.TCPAddr); ok {
			rc := replicaConnection{tcp.IP.String() + ":" + args[1], conn, &sync.Mutex{}}
			replicaConsMutex.Lock()
			replicaCons = append(replicaCons, rc)
			fmt.Printf("%s. Added replica: %v\n", state.conId, rc)
			replicaConsMutex.Unlock()
		}
	}
	if args[0] == "GETACK" && args[1] == "*" {
		//replconf is 37 bytes
		return marshalArrayOfBulkStrings([]string{"REPLCONF", "ACK", strconv.Itoa(replicaState.bytesGot)}, conn)
	}

	return marshalSimpleString("OK", conn)
}
