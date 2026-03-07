package main

import (
	"errors"
	"fmt"
	"net"
	"strconv"
)

var lists = make(map[string][]string)

func handleRpush(args []string, conn net.Conn) error {
	if len(args) < 2 {
		return errors.New("RPUSH requires at least 2 arguments: list, element1, element2, ...")
	}
	name := args[0]
	value := args[1:]
	list, ok := lists[name]
	if !ok {
		list = make([]string, 0)
	}
	list = append(list, value...)
	lists[name] = list
	fmt.Fprintf(conn, ":%d\r\n", len(list))
	return nil
}

func handlLrange(args []string, conn net.Conn) error {
	if len(args) != 3 {
		return errors.New("RPUSH requires 3 arguments: list, start, stop")
	}

	start, err := strconv.Atoi(args[1])
	if err != nil {
		return err
	}
	end, err := strconv.Atoi(args[2])
	if err != nil {
		return err
	}

	name := args[0]
	list, ok := lists[name]
	if !ok {
		list = []string{}
	}

	if int(start) > len(list) {
		list = []string{}
		start = 0
	}

	if int(end) > len(list) {
		end = len(list) - 1
	}

	return marshalArrayOfStrings(list[start:end+1], conn)
}
