package main

import (
	"errors"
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
	return marshalInt(len(list), conn)
}

func handleLpush(args []string, conn net.Conn) error {
	if len(args) < 2 {
		return errors.New("LPUSH requires at least 2 arguments: list, element1, element2, ...")
	}
	name := args[0]
	value := args[1:]
	prepend := make([]string, len(value))
	for i := range value {
		prepend[len(value)-i-1] = value[i]
	}
	list := lists[name]
	list = append(prepend, list...)
	lists[name] = list
	return marshalInt(len(list), conn)
}

func handlLlen(args []string, conn net.Conn) error {
	if len(args) != 1 {
		return errors.New("LLEN <list_name>")
	}
	return marshalInt(len(lists[args[0]]), conn)
}

func handlLpop(args []string, conn net.Conn) error {
	if len(args) == 0 {
		return errors.New("LPOP <list_name> (number of elements to pop)")
	}

	list, ok := lists[args[0]]
	if !ok || len(list) == 0 {
		return marshalNilBulkString(conn)
	}
	
	
	if len(args) > 1 {
		end, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		end = min(len(list), end)
		end = max(0, end)
		lists[args[0]] = list[end:]
		return marshalArrayOfStrings(list[0:end], conn)
	} else {
		lists[args[0]] = list[1:]
		return marshalBulkString(lists[args[0]][0], conn)
	}

}

func handlLrange(args []string, conn net.Conn) error {
	if len(args) != 3 {
		return errors.New("LRANGE requires 3 arguments: list, start, stop")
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

	if start < 0 {
		start = max(0, len(list)+start)
	}
	if int(start) > len(list) {
		list = []string{}
		start = 0
	}

	if end < 0 {
		end = max(0, len(list)+end)
	}
	if int(end) > len(list) {
		end = len(list) - 1
	}

	return marshalArrayOfStrings(list[start:end+1], conn)
}

