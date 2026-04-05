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
)

type clientState struct {
	transactionCommands [][]string
	inTransaction       bool
	bytesGot            int
	connectionId        string
}

var masterHost string
var masterPort int

func main() {
	portArg := flag.CommandLine.Int("port", 6379, "server port")
	replicaFlag := flag.CommandLine.String("replicaof", "", "run as a replica of a master")
	flag.Parse()

	l, err := net.Listen("tcp", "127.0.0.1:"+strconv.FormatInt(int64(*portArg), 10))
	if err != nil {
		println("Failed to start connection ", err)
		os.Exit(1)
	}
	defer l.Close()
	fmt.Println("Listening on ", l.Addr().String())

	if err := startReplica(*replicaFlag, *portArg); err != nil {
		println("Error starting replica", err.Error())
		os.Exit(1)
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handleConnectionAsMaster(conn)
	}

}

func sendRequest(conn io.ReadWriter, request ...string) ([]string, error) {
	println("Request: ", fmt.Sprintf("%v", request))
	if err := marshalArrayOfBulkStrings(request, conn); err != nil {
		return nil, err
	}
	reader := bufio.NewReader(conn)
	resp, _, err := parse(reader)
	if err != nil {
		return nil, err
	}
	println("Response: ", fmt.Sprintf("%v", resp))
	return resp, err
}

func handleConnection(conn io.ReadWriter, connectionId string) error {

	state := clientState{}

	for {
		state.connectionId = connectionId
		args, gotBytes, err := parse(bufio.NewReader(conn))
		state.bytesGot += gotBytes

		fmt.Printf("Client %s. Bytes got: %d\n", state.connectionId, state.bytesGot)

		if err == io.EOF {
			println("Client closed connection")
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Bad args: %v\n", err)
			err := marshalError(err, conn)
			if err != nil {
				break
			}
			continue
		}

		fmt.Printf("In transaction: %v. Args: %v\n", state.inTransaction, args)
		if state.inTransaction {
			state, err = handleTransaction(args, conn, state)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error processing transaction: %v\n", err)
				if err := marshalError(err, conn); err != nil {
					break
				}
			}
			continue
		}

		s, err, stateChanged := handleCommand(args, conn, state)
		resendCommandToReplicas(args, stateChanged)
		state = s

		if err != nil {
			fmt.Printf("Error processing command: %v\n", err)
			err := marshalError(err, conn)
			if err != nil {
				break
			}
			continue
		}

	}

	return nil
}

// bool - state changed
func handleCommand(args []string, conn io.ReadWriter, state clientState) (clientState, error, bool) {
	cmd := strings.ToUpper(args[0])

	switch cmd {
	//single_value
	case "SET":
		return state, handleSet(args[1:], conn), true
	case "GET":
		return state, handleGet(args[1:], conn), false
	case "INCR":
		return state, handleIncr(args[1:], conn), true

	//stream
	case "XADD":
		return state, handleXadd(args[1:], conn), true
	case "XRANGE":
		return state, handleXrange(args[1:], conn), false
	case "XREAD":
		return state, handleXread(args[1:], conn), false

	//list
	case "RPUSH":
		return state, handleRpush(args[1:], conn), true
	case "LPUSH":
		return state, handleLpush(args[1:], conn), true
	case "LRANGE":
		return state, handlLrange(args[1:], conn), false
	case "LLEN":
		return state, handlLlen(args[1:], conn), false
	case "LPOP":
		return state, handlLpop(args[1:], conn), true
	case "BLPOP":
		return state, handlBlpop(args[1:], conn), true

	//service
	case "PING":
		return state, handlePing(conn), false
	case "ECHO":
		return state, handleEcho(args[1:], conn), false
	case "TYPE":
		return state, handleType(args[1:], conn), false
	case "INFO":
		return state, handleInfo(args[1:], conn), false
	case "PSYNC":
		return state, handlePsync(args[1:], conn), false

	//transaction
	case "MULTI":
		s, err := handleMulti(args[1:], conn, state)
		return s, err, false
	case "EXEC":
		s, err := handleExec(args[1:], conn, state)
		return s, err, false
	case "DISCARD":
		s, err := handleDiscard(args[1:], conn, state)
		return s, err, false

	//replication
	case "REPLCONF":
		return state, handleReplconf(args[1:], conn, state), false

	default:
		return state, errors.New("Bad command"), false
	}

}
