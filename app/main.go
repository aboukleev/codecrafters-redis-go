package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"sync"
)

func main() {
	portArg := flag.CommandLine.Int("port", 6379, "server port")
	replicaFlag := flag.CommandLine.String("replicaof", "", "run as a replica of a master")
	dir := flag.CommandLine.String("dir", "/tmp", "path where dbfile is stored")
	dbfilename := flag.CommandLine.String("dbfilename", "", "the name of dbfile")
	flag.Parse()

	loadPersistedState(dir, dbfilename)

	l, err := net.Listen("tcp", "127.0.0.1:"+strconv.FormatInt(int64(*portArg), 10))
	if err != nil {
		fmt.Printf("Failed to start connection %v \n", err)
		os.Exit(1)
	}
	fmt.Printf("Redis server listening on: %s\n", l.Addr().String())
	defer l.Close()

	if replicaFlag != nil && *replicaFlag != "" {
		if err := startReplica(*replicaFlag, *portArg); err != nil {
			fmt.Printf("Error starting replica %v", err)
		}
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		cl := &client{
			conn,
			bufio.NewReader(conn),
			CLI,
			transaction{},
			0,
			0,
			make(chan msg, 1),
			&sync.Mutex{},
			false,
			users["default"],
			authenticatedByDefault(),
		}
		go handleConnection(cl)
	}
}

func loadPersistedState(dir *string, dbfilename *string) {
	if dir != nil && dbfilename != nil {
		setConfigParam("dir", *dir)
		setConfigParam("dbfilename", *dbfilename)
		f, err := os.Open(*dir + "/" + *dbfilename)
		if err != nil {
			fmt.Printf("Error reading rdb file: %v\n", err)
		} else {
			defer f.Close()
			loadRdb(bufio.NewReader(f))
		}
	}
}
