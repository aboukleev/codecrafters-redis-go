package main

import (
	"errors"
	"fmt"
	"net"
)

var lists = make(map[string][]string)

func handleRpush(args []string, conn net.Conn) error {
	if len(args) != 2 {
		return errors.New("RPUSH requires 2 arguments: list, element")
	}
	var name = args[0]
	var value = args[1:]
	list, ok := lists[name]
	if !ok {
		list = make([]string, 0)
	}
	list = append(list, value...)
	lists[name] = list
	fmt.Fprintf(conn, ":%d\r\n", len(list))
	return nil
}
