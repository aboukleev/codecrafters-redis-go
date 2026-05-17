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
	//config params
	portArg := flag.CommandLine.Int("port", 6379, "server port")

	replicaFlag := flag.CommandLine.String("replicaof", "", "run as a replica of a master")

	workdir, _ := os.Getwd()

	dir := flag.CommandLine.String("dir", workdir, "path where dbfile is stored")
	setConfigParam("dir", dir)
	dbfilename := flag.CommandLine.String("dbfilename", "", "the name of dbfile")
	setConfigParam("dbfilename", dbfilename)

	appendonly := flag.CommandLine.String("appendonly", "no",
		"Controls whether AOF persistence is enabled or disabled")
	setConfigParam("appendonly", appendonly)
	appenddirname := flag.CommandLine.String("appenddirname", "appendonlydir",
		"The subdirectory under dir where AOF and manifest files are stored")
	setConfigParam("appenddirname", appenddirname)
	appendfilename := flag.CommandLine.String("appendfilename", "appendonly.aof",
		"The name of the append-only file that records write operations")
	setConfigParam("appendfilename", appendfilename)
	appendfsync := flag.CommandLine.String("appendfsync", "everysec",
		"How often buffered writes are flushed to the AOF file on disk")
	setConfigParam("appendfsync", appendfsync)

	flag.Parse()

	loadPersistedState()
	go startAofReplication()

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
