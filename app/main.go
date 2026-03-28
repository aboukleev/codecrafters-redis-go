package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

type clientState struct {
	transactionCommands [][]string
	inTransaction       bool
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

	masterConn, err := initReplication(*replicaFlag, *portArg)
	if err != nil {
		println("Failed to start replication", err.Error())
	}
	if masterConn != nil {
		defer masterConn.Close()
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handleConnection(conn)
	}

}

func initReplication(replicaArg string, replicaPort int) (net.Conn, error) {
	if replicaArg != "" {
		hp := strings.Split(replicaArg, " ")
		if len(hp) < 2 {
			return nil, errors.New("Cannot parse host port in --replicaof flag")
		}
		masterHost = hp[0]
		mp, err := strconv.Atoi(hp[1])
		if err != nil {
			return nil, err
		}
		masterPort = mp
		conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", masterHost, masterPort))
		if err != nil {
			return nil, err
		}

		if _, err = requestMaster(conn, "PING"); err != nil {
			return nil, err
		}
		if _, err := requestMaster(conn, "REPLCONF", "listening-port", strconv.Itoa(replicaPort)); err != nil {
			return nil, err
		}
		if _, err := requestMaster(conn, "REPLCONF", "capa", "psync2"); err != nil {
			return nil, err
		}
		fmt.Println("Connected to master: ", masterHost, masterPort)
		if _, err := requestMaster(conn, "PSYNC", "?", "-1"); err != nil {
			return nil, err
		}
		receiveRdb(bufio.NewReader(conn))
		fmt.Println("Synced to master.")
		return conn, nil
	} else {
		return nil, nil
	}
}

func requestMaster(conn net.Conn, request ...string) ([]string, error) {
	fmt.Fprintf(os.Stdout, "Master request: %v\n", request)
	if err := marshalArrayOfBulkStrings(request, conn); err != nil {
		return nil, err
	}
	reader := bufio.NewReader(conn)
	resp, err := parse(reader)
	fmt.Fprintf(os.Stdout, "Master response: %v\n", resp)
	return resp, err
}

func handleConnection(conn net.Conn) error {
	fmt.Println("Connection opened", conn.RemoteAddr().String())
	defer func() {
		conn.Close()
		println("Connection closed: ", conn.RemoteAddr().String())
	}()

	state := clientState{}

	reader := bufio.NewReader(conn)

	for {
		args, err := parse(reader)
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

		state, err = handleCommand(args, conn, state)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error processing command: %v\n", err)
			err := marshalError(err, conn)
			if err != nil {
				break
			}
			continue
		}
	}

	return nil
}

func handleCommand(args []string, conn net.Conn, state clientState) (clientState, error) {
	cmd := strings.ToUpper(args[0])

	switch cmd {
	//single_value
	case "SET":
		return state, handleSet(args[1:], conn)
	case "GET":
		return state, handleGet(args[1:], conn)
	case "INCR":
		return state, handleIncr(args[1:], conn)

	//stream
	case "XADD":
		return state, handleXadd(args[1:], conn)
	case "XRANGE":
		return state, handleXrange(args[1:], conn)
	case "XREAD":
		return state, handleXread(args[1:], conn)

	//list
	case "RPUSH":
		return state, handleRpush(args[1:], conn)
	case "LPUSH":
		return state, handleLpush(args[1:], conn)
	case "LRANGE":
		return state, handlLrange(args[1:], conn)
	case "LLEN":
		return state, handlLlen(args[1:], conn)
	case "LPOP":
		return state, handlLpop(args[1:], conn)
	case "BLPOP":
		return state, handlBlpop(args[1:], conn)

	//service
	case "PING":
		return state, handlePing(conn)
	case "ECHO":
		return state, handleEcho(args[1:], conn)
	case "TYPE":
		return state, handleType(args[1:], conn)
	case "INFO":
		return state, handleInfo(args[1:], conn)
	case "REPLCONF":
		return state, handleReplconf(args[1:], conn)
	case "PSYNC":
		return state, handlePsync(args[1:], conn)

	//transaction
	case "MULTI":
		return handleMulti(args[1:], conn)
	case "EXEC":
		return handleExec(args[1:], conn, state)
	case "DISCARD":
		return handleDiscard(args[1:], conn, state)

	default:
		return state, errors.New("Bad command")
	}
}
