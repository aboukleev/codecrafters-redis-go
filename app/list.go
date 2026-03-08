package main

import (
	"io"
	"strconv"
	"time"
)

var lists = make(map[string][]string)

var clientWaiting = make(map[string][]chan any)

func handleRpush(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "RPUSH", "list_name", "element1..."); err != nil {
		return err
	}

	name := args[0]
	value := args[1:]
	list, ok := lists[name]
	if !ok {
		list = make([]string, 0)
	}
	list = append(list, value...)
	lists[name] = list
	go wakeWaitingChannels(name, len(value))
	return marshalInt(len(list), wr)
}

func handleLpush(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "LPUSH", "list_name", "element1..."); err != nil {
		return err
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
	go wakeWaitingChannels(name, len(value))

	return marshalInt(len(list), wr)
}

func wakeWaitingChannels(name string, appended int) {
	channels := clientWaiting[name]
	var i int
	for ; i < appended && i < len(channels); i++ {
		channels[i] <- "List has elements"
		<-channels[i]

	}
	clientWaiting[name] = clientWaiting[name][i:]
}

func handlLlen(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "LLEN", "list_name"); err != nil {
		return err
	}
	return marshalInt(len(lists[args[0]]), wr)
}

func handlLpop(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "LPOP", "list_name"); err != nil {
		return err
	}

	list, ok := lists[args[0]]
	if !ok || len(list) == 0 {
		return marshalNilBulkString(wr)
	}

	if len(args) > 1 {
		end, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		end = min(len(list), end)
		end = max(0, end)
		lists[args[0]] = list[end:]
		return marshalArrayOfStrings(list[0:end], wr)
	} else {
		lists[args[0]] = list[1:]
		return marshalBulkString(list[0], wr)
	}

}

func handlBlpop(args []string, wr io.Writer) error {

	if err := validateNumOfArgs(args, "BLPOP", "list_name", "timeout_secs"); err != nil {
		return err
	}

	name := args[0]
	timeout, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return err
	}
	if timeout == 0 {
		timeout = 1000000
	}
	var block chan any
	for {
		if len(lists[name]) == 0 {
			block = make(chan any, 1)
			clientWaiting[name] = append(clientWaiting[name], block)
			timer := time.NewTimer(time.Duration(timeout * float64(time.Second)))
			defer timer.Stop()
			select {
			case <-block:
				continue
			case <-timer.C:
				block <- "Closed"
				return marshalNilArray(wr)
			}
		} else {
			break
		}
	}

	list := lists[name]
	lists[name] = list[1:]
	resp := []string{name, list[0]}
	if block != nil {
		block <- "Processed"
	}
	return marshalArrayOfStrings(resp, wr)
}

func handlLrange(args []string, wr io.Writer) error {
	if err := validateNumOfArgs(args, "LRANGE", "list_name", "start<0-based>", "stop<inclusive>"); err != nil {
		return err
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

	return marshalArrayOfStrings(list[start:end+1], wr)
}
