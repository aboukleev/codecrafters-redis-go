package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
)

type clientState struct {
	transactionCommands [][]string
	inTransaction       bool
	bytesGot            int
	connectionId        string
}

var masterHost string
var masterPort int
var readyLock sync.Mutex

func main() {
	portArg := flag.CommandLine.Int("port", 6379, "server port")
	replicaFlag := flag.CommandLine.String("replicaof", "", "run as a replica of a master")
	flag.Parse()

	l, err := net.Listen("tcp", "127.0.0.1:"+strconv.FormatInt(int64(*portArg), 10))
	if err != nil {
		fmt.Println("Failed to start connection ", err)
		os.Exit(1)
	}
	defer l.Close()
	fmt.Println("Listening on ", l.Addr().String())

	if err := startReplica(*replicaFlag, *portArg); err != nil {
		fmt.Println("Error starting replica", err.Error())
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handleConnectionAsMaster(conn)
	}

}

func sendRequest(r *bufio.Reader, wr io.Writer, request ...string) ([]string, error) {
	fmt.Println("Request: ", fmt.Sprintf("%v", request))
	if err := marshalArrayOfBulkStrings(request, wr); err != nil {
		return nil, err
	}
	resp, _, err := parse(r)
	if err != nil {
		return nil, err
	}
	fmt.Println("Response: ", fmt.Sprintf("%v", resp))
	return resp, err
}

func handleConnection(conn io.ReadWriter, connectionId string) (err error) {
	state := clientState{}
	for {
		if masterHost != "" {
			readyLock.Lock()
			readyLock.Unlock()
		}
		r := bufio.NewReader(conn)
		state, err = handleRequest(state, r, conn, conn, connectionId)
		if err != nil {
			return err
		}
	}
}

func handleRequest(state clientState, r *bufio.Reader, wr io.Writer, conn io.ReadWriter, connectionId string) (clientState, error) {
	state.connectionId = connectionId
	args, gotBytes, err := parse(r)
	state.bytesGot += gotBytes

	fmt.Printf("Client %s. Bytes got: %d\n", state.connectionId, state.bytesGot)

	if err == io.EOF {
		println("Client closed connection")
		return state, err
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Bad args: %v\n", err)
		if err := marshalError(err, wr); err != nil {
			return state, err
		}
		return state, nil
	}

	fmt.Printf("In transaction: %v. Args: %v\n", state.inTransaction, args)
	if state.inTransaction {
		state, err = handleTransaction(args, wr, conn, state)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error processing transaction: %v\n", err)
			if err := marshalError(err, wr); err != nil {
				return state, err
			}
		}
		return state, nil
	}

	s, err, stateChanged := handleCommand(args, wr, conn, state)
	resendCommandToReplicas(args, stateChanged)
	state = s

	if err != nil {
		fmt.Printf("Error processing command: %v\n", err)
		if err := marshalError(err, wr); err != nil {
			return state, err
		}
	}

	return state, nil
}

// bool - state changed
func handleCommand(args []string, wr io.Writer, conn io.ReadWriter, state clientState) (clientState, error, bool) {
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
		return state, handlePsync(args[1:], wr), false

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
		return state, handleReplconf(args[1:], conn, state), false
	case "WAIT":
		return state, handleWait(args[1:], wr, state), false

	default:
		return state, errors.New("Bad command"), false
	}

}
